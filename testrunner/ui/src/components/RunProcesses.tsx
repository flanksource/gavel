import { ProcessTracePanel } from '@flanksource/clicky-ui/data';
import { Button } from '@flanksource/clicky-ui/components';
import { UiBeaker } from '@flanksource/clicky-ui/icons';
import type { ProcessTraceState } from '../hooks/use-process-trace';
import type { ProcessStepLink } from '../utils';
import { Field } from './Field';

export interface RunProcessesProps {
  /** The run's process capture, as useProcessTrace reads it. */
  trace: ProcessTraceState;
  /** The key of the selected process, or null. */
  selectedKey: string | null;
  onSelect: (key: string) => void;
  hideExited: boolean;
  onHideExitedChange: (hide: boolean) => void;
  expandAll: boolean | null;
  onExpandAllChange: (next: boolean | null) => void;
  /** The fixture step that started each pid, linked from the process that has one. */
  stepLinks?: Map<number, ProcessStepLink>;
  onOpenStep?: (link: ProcessStepLink) => void;
  /** Why the run has no process details, shown in place of the view. */
  unavailable?: string;
  className?: string;
}

function StepLink({ link, onOpen }: { link: ProcessStepLink; onOpen: (link: ProcessStepLink) => void }) {
  return (
    <Field title="Step">
      <Button type="button" variant="link" size="sm" className="h-auto p-0" onClick={() => onOpen(link)}>
        <UiBeaker className="mr-1" />
        {link.name}
      </Button>
    </Field>
  );
}

/**
 * The Processes view of a run: clicky-ui's `ProcessTracePanel` over gavel's
 * capture, with a link to the fixture step that started a process. Collect and
 * refresh need the run's live capture (`trace.canCollect`): a stored run shows
 * what was recorded and offers neither.
 */
export function RunProcesses({ trace, stepLinks, onOpenStep, unavailable, className, ...view }: RunProcessesProps) {
  const renderLinks = stepLinks && onOpenStep && ((node: { pid: number }) => {
    const link = stepLinks.get(node.pid);
    return link ? <StepLink link={link} onOpen={onOpenStep} /> : null;
  });
  return (
    <ProcessTracePanel
      {...view}
      {...(className ? { className } : {})}
      nodes={trace.nodes}
      samples={trace.samples}
      stacks={trace.stacks}
      goprof={trace.goprof}
      {...(trace.goprofExportUrl ? { goprofExportUrl: trace.goprofExportUrl } : {})}
      loading={trace.loading}
      {...(trace.error ? { error: trace.error } : {})}
      {...(unavailable ? { unavailable } : {})}
      {...(trace.canCollect ? { onCollectStack: trace.collectStack, onRefreshFacets: trace.refreshFacets } : {})}
      collecting={trace.collecting}
      {...(trace.collectError ? { collectError: trace.collectError } : {})}
      refreshing={trace.refreshing}
      {...(trace.refreshError ? { refreshError: trace.refreshError } : {})}
      {...(renderLinks ? { renderLinks } : {})}
    />
  );
}
