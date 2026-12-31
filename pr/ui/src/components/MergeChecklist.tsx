import { useState } from 'react';
import { Button, DropdownMenu, HoverCard } from '@flanksource/clicky-ui/components';
import { UiChevronDown, UiError, UiPass, UiWarningTriangle } from '@flanksource/clicky-ui/icons';
import type { MergeBlock } from './prMergeStatus';

export function MergeSummary({ block }: { block: MergeBlock }) {
  const [placement, setPlacement] = useState<'top' | 'bottom'>();
  const count = block.failures.length;
  const failed = block.required.filter(check => check.status === 'Failed').length;
  const waiting = block.required.filter(check => check.status === 'Pending' || check.status === 'Missing').length;
  const other = block.required.length > 0 && !block.rulesError;
  const checklist = <MergeChecklist block={block} />;
  const trigger = (
    <Button variant="ghost" size="sm" className="h-auto flex-wrap gap-x-3 gap-y-1 px-1 py-0 text-xs"
      onMouseEnter={({ currentTarget }) => {
        if (currentTarget.getAttribute('aria-expanded') === 'true') return;
        const { top, bottom } = currentTarget.getBoundingClientRect();
        setPlacement(top > window.innerHeight - bottom ? 'top' : 'bottom');
      }}>
      {block.conflicts === 'None' ? (
        <span className="inline-flex items-center gap-1 text-green-600"><UiPass aria-hidden />No Git conflicts</span>
      ) : block.conflicts === 'Present' ? (
        <span className="inline-flex items-center gap-1 text-red-600"><UiError aria-hidden />Git conflicts</span>
      ) : (
        <span className="inline-flex items-center gap-1 text-yellow-600"><UiWarningTriangle aria-hidden />Git conflicts unknown</span>
      )}
      {failed > 0 && (
        <span className="inline-flex items-center gap-1 text-red-600"><UiError aria-hidden />
          {failed} required {failed === 1 ? 'check' : 'checks'} failed
        </span>
      )}
      {waiting > 0 && (
        <span className="inline-flex items-center gap-1 text-yellow-600"><UiWarningTriangle aria-hidden />
          {waiting} required {waiting === 1 ? 'check' : 'checks'} pending
        </span>
      )}
      {block.conflicts !== 'Present' && !failed && !waiting && (
        <span className="inline-flex items-center gap-1 text-yellow-600"><UiWarningTriangle aria-hidden />Branch blocked</span>
      )}
      {count > 0 && (
        <span className="inline-flex items-center gap-1 text-red-600"><UiError aria-hidden />
          {other ? count + ' other ' + (count === 1 ? 'failure' : 'failures') : count + ' failed ' + (count === 1 ? 'check' : 'checks')}
        </span>
      )}
      <UiChevronDown aria-hidden className="text-muted-foreground" />
    </Button>
  );
  const panel = 'w-80 max-w-[calc(100vw-1rem)] overflow-y-auto whitespace-normal p-1';
  return (
    <HoverCard placement={placement} delay={200} arrow={false} cardClassName={placement ? panel + ' max-h-[calc(50vh-3rem)]' : 'hidden'} className="min-w-0" trigger={
      <DropdownMenu menuLabel="Merge details" trigger={trigger} onOpenChange={() => setPlacement(undefined)}
        className="min-w-0" menuClassName={panel + ' max-h-[70vh]'}>
        {close => (
          <>
            {checklist}
            <Button variant="ghost" size="sm" role="menuitem" className="w-full" onClick={close}>Close</Button>
          </>
        )}
      </DropdownMenu>
    }>
      {placement && checklist}
    </HoverCard>
  );
}

export function MergeChecklist({ block }: { block: MergeBlock }) {
  const rows: { key?: string; name: string; status: string; group?: boolean }[] = [{ name: 'Git conflicts', status: block.conflicts }];
  const passed = block.required.filter(c => c.status === 'Passed').length;
  if (block.rulesError) rows.push({ name: 'Branch rules unavailable', status: 'Unknown' });
  if (block.conflicts !== 'Present' && !block.reasons.length && !block.requirements.length && !block.rulesError && passed === block.required.length) {
    rows.push({ name: 'Branch requirements', status: 'Blocked' });
  }
  if (block.required.length) {
    rows.push({ name: 'Required checks', status: passed + '/' + block.required.length + ' passed', group: true });
    rows.push(...block.required);
  }
  rows.push(...block.requirements);
  rows.push(...block.reasons.map(name => ({ key: `reason:${name}`, name, status: 'Blocked' })));
  if (block.failures.length && block.required.length && !block.rulesError) {
    rows.push({ name: 'Other failing checks', status: String(block.failures.length), group: true });
  }
  rows.push(...block.failures.map(check => ({ ...check, status: 'Failed' })));
  // A name can repeat: two apps can report the same check.
  const seen = new Map<string, number>();
  return (
    <ul aria-label="Merge checklist" className="divide-y divide-border rounded-md border border-border px-3 text-xs">
      {rows.map(({ key: rowKey, name, status, group }) => {
        const id = rowKey ?? name;
        const occurrence = (seen.get(id) ?? 0) + 1;
        seen.set(id, occurrence);
        const key = `${id}#${occurrence}`;
        if (group) return (
          <li key={key} className="flex justify-between gap-2 py-1.5 font-semibold">
            <span>{name}</span><span>{status}</span>
          </li>
        );
        const failed = status === 'Failed' || status === 'Present';
        const ok = status === 'None' || status === 'Passed' || status === 'Approved';
        const Icon = failed ? UiError : ok ? UiPass : UiWarningTriangle;
        const color = failed ? 'text-red-600' : ok ? 'text-green-600' : 'text-yellow-600';
        return (
          <li key={key} className="flex items-center gap-2 py-1.5">
            <Icon aria-hidden className={color + ' shrink-0'} />
            <span className="min-w-0 flex-1 break-words">{name}</span>
            <span className={color}>{status}</span>
          </li>
        );
      })}
    </ul>
  );
}
