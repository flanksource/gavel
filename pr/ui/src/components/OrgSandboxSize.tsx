// The organization's own sandbox size in its settings: every member sees the CPU and memory its
// substrate environments get and the most its admins may set; an admin sets it within that, warned
// when it is more than a concurrent budget lets one run hold.
import { queryKeys } from '../query';
import { useBudgets } from './OrgBudgets';
import { SandboxSizeEditor, figure, sizeName, type EnteredSize, type PlatformSandboxSize, type PlatformSize } from './SandboxSize';

// OrgSandboxSize is the organization's sandbox size, the most its admins may set, when they are
// capped, and whether the caller may change it.
export interface OrgSandboxSize extends PlatformSandboxSize {
  max?: PlatformSize;
  canEdit: boolean;
}

export function OrgSandboxSizePanel() {
  const budgets = useBudgets();
  // overBudgets say which concurrent budgets entered is more than: a run that big is refused.
  const overBudgets = (entered: EnteredSize | null): string[] => {
    if (!entered) return [];
    return (budgets.data?.budgets ?? []).flatMap(budget => {
      if (budget.kind !== 'concurrent') return [];
      if (budget.resource === 'cpu' && entered.cpu > budget.amount) {
        return [`${figure(entered.cpu)} CPU is more than the concurrent CPU budget of ${figure(budget.amount)} cores, so every run would be refused until the budget is raised.`];
      }
      if (budget.resource === 'memory' && entered.memory > budget.amount) {
        return [`${figure(entered.memory)} GiB is more than the concurrent memory budget of ${figure(budget.amount)} GiB, so every run would be refused until the budget is raised.`];
      }
      return [];
    });
  };

  return (
    <SandboxSizeEditor<OrgSandboxSize>
      className="flex flex-col gap-2 text-sm"
      header={(
        <>
          <h3 className="text-lg font-semibold tracking-tight">Sandbox size</h3>
          <p className="leading-relaxed text-muted-foreground">
            The CPU and memory substrate gives each of this organization's sandbox environments, and holds it to.
            Runs started from now on get the new size; runs already going keep theirs.
          </p>
        </>
      )}
      url="/api/sandbox-size"
      queryKey={queryKeys.sandboxSize()}
      canEdit={data => data.canEdit}
      hideWithoutSizes
      changes={[queryKeys.sandboxTemplate()]}
      notes={(data, entered) => (
        <>
          {data.max && <p className="text-xs text-muted-foreground">{`An organization admin can set up to ${sizeName(data.max)}.`}</p>}
          {!data.canEdit && <p className="text-xs text-muted-foreground">Only an organization admin can change the sandbox size.</p>}
          {data.canEdit && overBudgets(entered).map(warning => <p key={warning} className="text-xs text-amber-600">{warning}</p>)}
        </>
      )}
    />
  );
}
