// The organization's sandbox template in its settings, read-only for every member: the substrate
// template its runs are created from, what it runs, and the hosts its runs may reach.
import { useQuery } from '@tanstack/react-query';
import { CopyButton } from '@flanksource/clicky-ui/components';
import { UiGlobe, UiLayers } from '@flanksource/clicky-ui/icons';
import { HttpError, fetchJSON, queryKeys } from '../query';
import { sizeName, type PlatformSize } from './SandboxSize';
import { SettingsDisclosure } from './settings/SettingsDisclosure';

// SandboxTemplate is the template the organization's runs are created from now: a copy of base at
// size running image (absent: base's own). uid is absent until a run or sticky sandbox makes it.
// egress are the hosts its runs and sticky sandboxes reach besides their model APIs.
export interface SandboxTemplate {
  name: string;
  uid?: string;
  size: PlatformSize;
  base: string;
  image?: string;
  egress: string[];
}

// useSandboxTemplate loads the organization's template; a dashboard without substrate answers 404.
export function useSandboxTemplate() {
  return useQuery({
    queryKey: queryKeys.sandboxTemplate(),
    queryFn: ({ signal }) => fetchJSON<SandboxTemplate>({ url: '/api/sandbox-template', signal, context: 'load the organization\'s sandbox template' }),
    retry: false,
  });
}

function Identifier({ label, value }: { label: string; value: string }) {
  return (
    <dd className="flex min-w-0 items-center justify-end gap-2 text-foreground">
      <span className="max-w-[34ch] truncate" title={value}>{label === 'UID' ? `UID ${value}` : value}</span>
      <CopyButton value={value} label={`Copy ${label}`} />
    </dd>
  );
}

export function OrgSandboxTemplatePanel() {
  const template = useSandboxTemplate();
  if (template.error instanceof HttpError && template.error.status === 404) return null;
  const data = template.data;

  return (
    <section className="divide-y divide-border border-t border-border text-sm">
      {data && (
        <>
          <SettingsDisclosure title="Sandbox template" icon={<UiLayers />} value={data.base}>
            <dl className="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-6 gap-y-2 rounded-xl bg-muted/50 px-4 py-3 [&>dd]:text-right">
              <dt>Base</dt>
              <dd className="pr-8">{`${data.base} · ${sizeName(data.size)}`}</dd>
              <dt>Name</dt>
              <Identifier label="template name" value={data.name} />
              <dt>Identifier</dt>
              {data.uid ? <Identifier label="UID" value={data.uid} /> : <dd>Not made yet: the next run or sticky sandbox makes it.</dd>}
              <dt>Image</dt>
              {data.image ? <Identifier label="image" value={data.image} /> : <dd>the base template's image</dd>}
            </dl>
            <p className="mt-3">New sandboxes boot from the image. Sticky sandboxes resume from snapshots.</p>
          </SettingsDisclosure>
          <SettingsDisclosure title="Network access" icon={<UiGlobe />} value={`${data.egress.length} ${data.egress.length === 1 ? 'host' : 'hosts'}`}>
            <ul aria-label="Hosts runs can reach" className="columns-2 gap-6 rounded-xl bg-muted/50 px-4 py-2 text-foreground">
              {[...data.egress].sort().map(host => <li key={host} className="break-inside-avoid py-1.5 [overflow-wrap:anywhere]">{host}</li>)}
            </ul>
            <p className="mt-3">Only these hosts (TLS, port 443) and your configured model APIs are accessible.</p>
          </SettingsDisclosure>
        </>
      )}
      {template.error && !(template.error instanceof HttpError && template.error.status === 404) && (
        <p role="alert" className="text-destructive">{template.error instanceof Error ? template.error.message : String(template.error)}</p>
      )}
    </section>
  );
}
