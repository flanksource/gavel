import { useState } from 'react';
import { Button, DropdownMenu, HoverCard } from '@flanksource/clicky-ui/components';
import { UiChevronDown, UiError, UiPass, UiWarningTriangle } from '@flanksource/clicky-ui/icons';
import type { MergeBlock } from './prMergeStatus';

export function MergeSummary({ block }: { block: MergeBlock }) {
  const [placement, setPlacement] = useState<'top' | 'bottom'>();
  const count = block.failures.length;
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
      {block.conflicts !== 'Present' && (
        <span className="inline-flex items-center gap-1 text-yellow-600"><UiWarningTriangle aria-hidden />Branch blocked</span>
      )}
      {count > 0 && (
        <span className="inline-flex items-center gap-1 text-red-600"><UiError aria-hidden />{count} failed {count === 1 ? 'check' : 'checks'}</span>
      )}
      <UiChevronDown aria-hidden className="text-muted-foreground" />
    </Button>
  );
  const panel = 'w-80 max-w-[calc(100vw-1rem)] max-h-[calc(50vh-3rem)] overflow-y-auto whitespace-normal p-1';
  return (
    <HoverCard placement={placement} delay={200} arrow={false} cardClassName={placement ? panel : 'hidden'} className="min-w-0" trigger={
      <DropdownMenu menuLabel="Merge details" trigger={trigger} onOpenChange={() => setPlacement(undefined)}
        className="min-w-0" menuClassName={panel}>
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
  const rows: { name: string; status: string }[] = [{ name: 'Git conflicts', status: block.conflicts }];
  if (block.conflicts !== 'Present' && !block.reasons.length) {
    rows.push({ name: 'Branch requirements', status: 'Blocked' });
  }
  rows.push(...block.reasons.map(name => ({ name, status: 'Blocked' })));
  rows.push(...block.failures.map(name => ({ name, status: 'Failed' })));
  return (
    <ul aria-label="Merge checklist" className="divide-y divide-border rounded-md border border-border px-3 text-xs">
      {rows.map(({ name, status }, index) => {
        const failed = status === 'Failed' || status === 'Present';
        const Icon = failed ? UiError : status === 'None' ? UiPass : UiWarningTriangle;
        const color = failed ? 'text-red-600' : status === 'None' ? 'text-green-600' : 'text-yellow-600';
        return (
          <li key={index} className="flex items-center gap-2 py-1.5">
            <Icon aria-hidden className={color + ' shrink-0'} />
            <span className="min-w-0 flex-1 break-words">{name}</span>
            <span className={color}>{status}</span>
          </li>
        );
      })}
    </ul>
  );
}
