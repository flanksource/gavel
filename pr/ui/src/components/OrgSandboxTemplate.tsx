// The organization's sandbox template in its settings, read-only for every member: the substrate
// template its runs are created from, what it runs, and the hosts its runs may reach.
import { useQuery } from '@tanstack/react-query';
import { HttpError, fetchJSON, queryKeys } from '../query';
import { sizeName, type PlatformSize } from './SandboxSize';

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

export function OrgSandboxTemplatePanel() {
  const template = useSandboxTemplate();
  if (template.error instanceof HttpError && template.error.status === 404) return null;
  const data = template.data;

  return (
    <section className="flex flex-col gap-2">
      <h3 className="font-medium">Sandbox template</h3>
      <p className="text-xs text-muted-foreground">
        The substrate template this organization's sandbox environments are created from. A new size makes a new
        template, since a template can't change; gavel deletes the old one once nothing runs from it.
      </p>
      {data && (
        <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
          <dt className="text-muted-foreground">Template</dt>
          <dd className="flex flex-col">
            <span className="font-mono">{data.name}</span>
            <span className="text-xs text-muted-foreground">
              {data.uid ? `UID ${data.uid}` : 'Not made yet: the next run or sticky sandbox makes it.'}
            </span>
          </dd>
          <dt className="text-muted-foreground">Made from</dt>
          <dd>{`A copy of ${data.base} at ${sizeName(data.size)}`}</dd>
          <dt className="text-muted-foreground">Image</dt>
          <dd className={data.image ? 'font-mono break-all' : undefined}>{data.image ?? 'the base template\'s image'}</dd>
          <dt className="text-muted-foreground">Snapshots</dt>
          <dd>No golden snapshot: each new environment boots from the image, so its first start takes longer; a sticky sandbox resumes from its own snapshots.</dd>
          <dt className="text-muted-foreground">Egress</dt>
          <dd className="flex flex-col gap-1">
            <ul aria-label="Hosts runs can reach" className="flex flex-wrap gap-x-3 font-mono text-xs">
              {data.egress.map(host => <li key={host}>{host}</li>)}
            </ul>
            <span className="text-xs text-muted-foreground">
              Over TLS on port 443, besides the APIs of the organization's model keys. Every other host is refused.
            </span>
          </dd>
        </dl>
      )}
      {template.error && !(template.error instanceof HttpError && template.error.status === 404) && (
        <p role="alert" className="text-destructive">{template.error instanceof Error ? template.error.message : String(template.error)}</p>
      )}
    </section>
  );
}
