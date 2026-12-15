import { useState, type ComponentProps } from 'react';
import { Button, DropdownMenu } from '@flanksource/clicky-ui/components';
import { UiCheck, UiChevronDown, UiChevronRight, UiCollapseAll, UiExpandAll, UiFolderGit2, UiLayers } from '@flanksource/clicky-ui/icons';
import { groupByRepo, prKey } from '../utils';
import type { PRItem } from '../types';
import { PRList } from './PRList';
import { MobilePRList } from './mobile/MobilePRList';
import { FilterBar } from './FilterBar';
import { PRRow, prStatusIcon, statusOrder } from './PRRow';

const storageKey = 'gavel.pr-ui.inbox.v1';
const modes = ['Repository', 'Status', 'No grouping'] as const;
type Preferences = { mode: typeof modes[number]; compact: boolean; collapsed: string[] };
type Props = ComponentProps<typeof PRList> & {
  filterBar: ComponentProps<typeof FilterBar>;
  refresh?: Pick<ComponentProps<typeof MobilePRList>, 'onRefresh' | 'refreshing'>;
};

function loadPreferences(): Preferences {
  try {
    const saved = JSON.parse(localStorage.getItem(storageKey) || '{}');
    return {
      mode: modes.find(mode => mode === saved.mode) ?? 'Repository',
      compact: saved.compact === true,
      collapsed: Array.isArray(saved.collapsed) ? saved.collapsed.filter((id: unknown) => typeof id === 'string') : [],
    };
  } catch {
    return { mode: 'Repository', compact: false, collapsed: [] };
  }
}

function inboxGroups({ prs, gavelResults }: Props, mode: Preferences['mode']) {
  if (mode === 'No grouping') return [{ id: '', name: '', items: prs }];
  if (mode === 'Repository') {
    const repos = groupByRepo(prs);
    const sameOwner = repos.every(repo => repo.repoOwner === repos[0].repoOwner);
    return repos.map(({ repo, repoShort, items }) => ({ id: `repo:${repo}`, name: sameOwner ? repoShort : repo, items }));
  }
  const byStatus = new Map<string, PRItem[]>();
  for (const pr of prs) {
    const { group } = prStatusIcon(pr, gavelResults?.[prKey(pr)]);
    if (!byStatus.has(group)) byStatus.set(group, []);
    byStatus.get(group)!.push(pr);
  }
  return statusOrder.flatMap(name => {
    const items = byStatus.get(name);
    return items ? [{ id: `status:${name}`, name, items }] : [];
  });
}

export function PRInbox(props: Props) {
  const { prs, selected, onSelect, unread, gavelResults, filterBar, refresh } = props;
  const mobile = !!refresh;
  const [prefs, setPrefs] = useState(loadPreferences);
  const { mode, compact, collapsed } = prefs;
  const groups = inboxGroups(props, mode);
  const grouped = mode !== 'No grouping' && prs.length > 0;
  const shortRepo = compact && prs.every(pr => pr.repo.split('/')[0] === prs[0].repo.split('/')[0]);
  const closed = new Set(collapsed);
  const allClosed = groups.every(group => closed.has(group.id));

  function update(change: Partial<Preferences>) {
    const next = { ...prefs, ...change };
    setPrefs(next);
    try { localStorage.setItem(storageKey, JSON.stringify(next)); } catch { /* Storage is optional. */ }
  }

  function collapse(ids: string[], hide: boolean) {
    const next = new Set(collapsed);
    for (const id of ids) {
      if (hide) next.add(id);
      else next.delete(id);
    }
    update({ collapsed: [...next] });
  }

  const ids = groups.map(group => group.id);
  const choice = (label: string, active: boolean) => (
    <span className="flex min-w-32 items-center justify-between gap-3 max-md:min-h-8 max-md:min-w-40 max-md:text-sm">{label}{active && <UiCheck aria-label="Selected" />}</span>
  );
  const menu = <DropdownMenu align="right" menuLabel="Pull request view" trigger={
    <Button size={mobile ? 'icon' : 'sm'} variant="ghost" className={mobile ? 'size-11 [&_svg]:size-5' : 'gap-1.5 text-[13px] text-muted-foreground'} aria-label={`Group by: ${mode}`}>
      <UiLayers />{!mobile && <><span className="@max-[420px]:sr-only">{mode}</span><UiChevronDown /></>}
    </Button>
  } items={[
    ...modes.map(value => ({ group: 'Group by', label: choice(value, mode === value), onSelect: () => update({ mode: value }) })),
    { group: 'Density', label: choice('Standard', !compact), onSelect: () => update({ compact: false }) },
    { group: 'Density', label: choice('Compact', compact), onSelect: () => update({ compact: true }) },
  ]} />;
  const rows = !prs.length ? <PRList {...props} /> : (
    <div className="pr-inbox min-h-0 flex-1 md:overflow-y-auto pb-3" data-compact={compact} data-grouped={grouped}>
      {groups.map(({ id, name, items }, index) => {
        const hidden = grouped && closed.has(id);
        const Chevron = hidden ? UiChevronRight : UiChevronDown;
        const status = prStatusIcon(items[0], gavelResults?.[prKey(items[0])]);
        const Icon = mode === 'Status' ? status.icon : UiFolderGit2;
        const uniform = hidden && mode === 'Repository' && items.every(pr => prStatusIcon(pr, gavelResults?.[prKey(pr)]).group === status.group);
        return <div key={id}>
          {grouped && <div className="pr-group flex items-center px-3">
            <Button variant="ghost" className="min-w-0 flex-1 justify-start gap-2 px-2 text-[13px] font-semibold" aria-expanded={!hidden}
              title={mode === 'Repository' ? items[0].repo : name} onClick={() => collapse([id], !hidden)}>
              <Chevron className="size-3 text-muted-foreground" /><Icon className={mode === 'Status' ? status.color : 'text-muted-foreground'} />
              <span className="truncate">{name}</span><span className="text-xs font-normal tabular-nums text-muted-foreground">{items.length}</span>
              {uniform && <span className="flex items-center gap-1 text-xs font-normal text-muted-foreground"><status.icon className={status.color} />{status.group}</span>}
            </Button>
            {!mobile && index === 0 && groups.length > 1 && <Button variant="ghost" size="sm" className="text-xs font-normal text-muted-foreground" onClick={() => collapse(ids, !allClosed)}>
              {allClosed ? 'Expand all' : 'Collapse all'}
            </Button>}
          </div>}
          {!hidden && items.map(pr => <PRRow key={prKey(pr)} pr={pr} viewer={props.viewer} mobile={mobile} inbox={{ compact, repo: mode === 'Repository' ? '' : shortRepo ? pr.repo.split('/').at(-1) : pr.repo, showStatus: mobile || mode !== 'Status' }}
            selected={!!selected && prKey(selected) === prKey(pr)} unread={unread?.[prKey(pr)]} gavelResults={gavelResults?.[prKey(pr)]} onClick={() => onSelect(pr)} />)}
        </div>;
      })}
    </div>
  );
  if (refresh) return <>
    <FilterBar {...filterBar} leading={<>
      {filterBar.leading}
      {grouped && <Button variant="ghost" size="icon" className="size-11 [&_svg]:size-5" aria-label={allClosed ? 'Expand all' : 'Collapse all'} onClick={() => collapse(ids, !allClosed)}>
        {allClosed ? <UiExpandAll /> : <UiCollapseAll />}
      </Button>}
      {menu}
    </>} />
    <MobilePRList {...props} {...refresh}>{rows}</MobilePRList>
  </>;
  return <>
    <div className="@container flex min-h-14 shrink-0 items-center gap-1 px-3">
      <h1 className="whitespace-nowrap"><span className="@max-[350px]:sr-only">Pull requests</span><span aria-hidden className="@min-[350px]:hidden">PRs</span> <span className="text-[13px] font-normal tabular-nums text-muted-foreground">{prs.length}</span></h1>
      {menu}
      <FilterBar {...filterBar} />
    </div>
    {rows}
  </>;
}
