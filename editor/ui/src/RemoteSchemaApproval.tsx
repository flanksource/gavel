import { useId } from "react";
import { Button } from "@flanksource/clicky-ui/components";

/**
 * Asks to fetch a remote schema the server would not fetch on its own. Allowing
 * is remembered in this browser; declining collapses the ask to one line.
 */
export function RemoteSchemaApproval({ location, declined, onAllow, onDecline, onReconsider }: {
  location: string;
  declined: boolean;
  onAllow: () => void;
  onDecline: () => void;
  onReconsider: () => void;
}) {
  const title = useId();
  if (declined)
    return (
      <p className="flex items-center gap-density-2 px-3 py-1 text-sm text-muted-foreground">
        Form not shown: its remote schema is not allowed.
        <Button variant="ghost" size="sm" onClick={onReconsider}>Review…</Button>
      </p>
    );
  return (
    <section aria-labelledby={title} className="mx-3 my-2 space-y-density-2 rounded-lg border border-border bg-card p-density-3 text-card-foreground">
      <h2 id={title} className="text-sm font-semibold">Fetch remote schema?</h2>
      <p className="text-sm text-muted-foreground">This file declares a schema hosted outside the workspace. Gavel downloads it, and the schemas it references, to build the form.</p>
      <code className="block break-all rounded-md bg-muted p-density-2 text-sm">{location}</code>
      <p className="text-xs text-muted-foreground">Your choice is remembered in this browser for this URL.</p>
      <div className="flex flex-wrap gap-density-2">
        <Button size="sm" onClick={onAllow}>Allow and fetch</Button>
        <Button variant="ghost" size="sm" onClick={onDecline}>Not now</Button>
      </div>
    </section>
  );
}
