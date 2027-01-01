import "./index.css";
import { createRoot } from "react-dom/client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { EventSourceProvider, ThemeProvider } from "@flanksource/clicky-ui/hooks";
import { ToastProvider } from "@flanksource/clicky-ui/components";
import { TimeseriesStreamProvider } from "@flanksource/clicky-ui/data";
import { ChatWindowManagerProvider } from "@flanksource/clicky-ui/ai";
import { ClerkProvider } from "@clerk/react";
import { App } from "./App";
import { type AuthConfig, loadAuthConfig } from "./authConfig";
import { AuthGate, SignedInGate } from "./components/AuthGate";
import { LinkAppPage, linkAppPath, SignInCallbackPage, signInCallbackPath } from "./components/AppLinks";
import { PRDialogProvider } from "./components/PRDialogProvider";
import { GitHubSetupPage } from "./components/GitHubConnect";
import { ProviderSetupPage } from "./components/settings/ProviderSetupPage";
import { setAuthMode } from "./query";
import { clerkPush, clerkReplace } from "./clerkNavigation";
import { ChatLayer, chatLayerEnabled } from "./components/ChatLayer";
import { openEventStream } from "./eventHub";
import { registerIconifyFallback } from "./icons/iconifyFallback";

// Resolves user-authored Iconify names on tag definitions. Every glyph the app
// itself draws is still imported offline; without this, clicky-ui's Icon renders
// a dashed placeholder for any runtime name. Registered before the first render
// because it sets module-global state.
registerIconifyFallback();

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: false,
      refetchOnWindowFocus: false,
    },
  },
});

const root = createRoot(document.getElementById("root")!);

// Clerk renders menus and dialogs outside the app shell. Use the same root
// theme variables there and in the embedded organization profile.
const clerkAppearance = {
  variables: {
    colorBackground: "var(--card)",
    colorForeground: "var(--card-foreground)",
    colorNeutral: "var(--foreground)",
    colorMuted: "var(--muted)",
    colorMutedForeground: "var(--muted-foreground)",
    colorInput: "var(--background)",
    colorInputForeground: "var(--foreground)",
    colorPrimary: "var(--primary)",
    colorPrimaryForeground: "var(--primary-foreground)",
  },
};

// render mounts the app for the server's sign-in mode. In clerk mode the gate wraps
// App from outside, so pages App returns early for are gated too.
function render(auth: AuthConfig) {
  setAuthMode(auth.mode);
  const hosted = auth.mode === "clerk";
  const app = (
    <QueryClientProvider client={queryClient}>
      {/* Routes every clicky-ui SSE-opening hook (useTaskRun, usePrompts,
          useLogTail, useDebugStream) through the same connection-multiplexing
          hub the app's own streams use, so they share the one real
          /api/events connection instead of opening native EventSources that
          would compete for Chrome's six-per-host HTTP/1.1 connection cap. */}
      <EventSourceProvider value={openEventStream}>
        {/* Batches every live metric widget (task pool and process gauges,
            ProcessTable core bars) into one /tasks/metrics/stream sub per
            window over that hub, instead of each series polling on its own. */}
        <TimeseriesStreamProvider>
        <ThemeProvider defaultTheme="system">
          {/* Bulk actions report their outcome as a toast: the results of a batch
              have nowhere to live inside DataTable's flex toolbar, and a partial
              failure needs more room than a toolbar row. */}
          <ToastProvider>
            <ChatWindowManagerProvider storageId="gavel-chat">
              {hosted && window.location.pathname === linkAppPath ? (
                <SignedInGate><LinkAppPage /></SignedInGate>
              ) : hosted && window.location.pathname === signInCallbackPath ? (
                <SignedInGate><SignInCallbackPage /></SignedInGate>
              ) : hosted ? (
                <AuthGate>
                  {/* GitHub returns here after the App is installed. */}
                  {window.location.pathname === "/github/setup" ? <GitHubSetupPage /> : <App />}
                </AuthGate>
              ) : window.location.pathname === "/settings/providers" ? (
                <ProviderSetupPage />
              ) : (
                <PRDialogProvider scope="local">
                  <App />
                  {chatLayerEnabled(window.location.pathname) && <ChatLayer />}
                </PRDialogProvider>
              )}
            </ChatWindowManagerProvider>
          </ToastProvider>
        </ThemeProvider>
        </TimeseriesStreamProvider>
      </EventSourceProvider>
    </QueryClientProvider>
  );
  root.render(
    hosted ? (
      <ClerkProvider publishableKey={auth.publishableKey ?? ""} appearance={clerkAppearance} afterSignOutUrl="/" routerPush={clerkPush} routerReplace={clerkReplace}>
        {app}
      </ClerkProvider>
    ) : (
      app
    ),
  );
}

loadAuthConfig().then(render, (error: unknown) => {
  root.render(
    <div className="flex min-h-screen items-center justify-center p-4 text-sm text-muted-foreground">
      gavel can't start: {error instanceof Error ? error.message : String(error)}
    </div>,
  );
});
