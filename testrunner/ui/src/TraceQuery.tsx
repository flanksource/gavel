import { useMemo } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ThemeProvider } from '@flanksource/clicky-ui/hooks';
import { EntityExplorerApp, createOperationsApiClient } from '@flanksource/clicky-ui/rpc';

export default function TraceQuery({ mount }: { mount: string }) {
  const client = useMemo(() => createOperationsApiClient({ baseUrl: mount }), [mount]);
  const cache = useMemo(() => new QueryClient(), [mount]);
  return (
    <QueryClientProvider client={cache}>
      <ThemeProvider>
        <EntityExplorerApp client={client} basePath={mount} />
      </ThemeProvider>
    </QueryClientProvider>
  );
}
