import { UiExternalLink } from '@flanksource/clicky-ui/icons';
import { currentAuthMode } from '../../query';

export function localProviderSetup() {
  return currentAuthMode() !== 'clerk' && ['localhost', '127.0.0.1', '[::1]'].includes(window.location.hostname);
}

export function ProviderSetupLink({ provider }: { provider?: string }) {
  if (!localProviderSetup()) return null;
  const search = provider ? '?provider=' + encodeURIComponent(provider) : '';
  return (
    <a href={'/settings/providers' + search} target="_blank" rel="noopener noreferrer"
      className="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
      title="Open Gavel provider setup in a new tab and keep this draft open">
      Set up provider <UiExternalLink aria-hidden className="size-3" />
    </a>
  );
}
