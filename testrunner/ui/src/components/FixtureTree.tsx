import { useMemo } from 'react';
import { Icon, Tree } from '@flanksource/clicky-ui/data';
import { UiAdd, UiRefresh } from '@flanksource/clicky-ui/icons';
import { fixtureTree, type FixtureEditFile, type FixtureTreeNode } from '../fixture-edit';

const ACTION = 'rounded p-1 hover:bg-muted';

export function FixtureTree({ files, roots, openPath, openStep, onOpen, onReload, onCreate }: {
  files: FixtureEditFile[];
  roots: number;
  openPath: string | undefined;
  /** The selected step's place in the open file's outline, or -1. */
  openStep: number;
  onOpen: (node: FixtureTreeNode) => void;
  onReload: () => void;
  onCreate?: (() => void) | undefined;
}) {
  const nodes = useMemo(() => fixtureTree(files, roots), [files, roots]);
  const selected = useMemo(() => {
    const step = openStep >= 0 ? findNode(nodes, node => node.key === `${openPath}#${openStep}`) : null;
    return step ?? findNode(nodes, node => node.type === 'file' && node.file?.path === openPath);
  }, [nodes, openPath, openStep]);
  return (
    <nav aria-label="Fixture files" className="flex h-full flex-col">
      <Tree<FixtureTreeNode>
        roots={nodes}
        getChildren={node => node.children}
        getKey={node => node.key}
        selected={selected}
        onSelect={onOpen}
        defaultOpen={node => node.type === 'folder' || node.file?.path === openPath}
        ariaLabel="Fixtures"
        searchLabel="Filter fixtures and steps"
        className="min-h-0 flex-1 overflow-auto"
        actions={(
          <>
            {onCreate && (
              <button type="button" className={ACTION} onClick={onCreate} title="New fixture" aria-label="New fixture"><UiAdd /></button>
            )}
            <button type="button" className={ACTION} onClick={onReload} title="Refresh the file list" aria-label="Refresh the file list"><UiRefresh /></button>
          </>
        )}
        renderRow={({ node }) => (
          <span className="flex min-w-0 flex-1 items-center gap-1.5" title={node.file?.parse_error ?? node.step?.kind ?? node.file?.path ?? node.label}>
            <Icon name={node.icon} className={node.file?.parse_error && node.type === 'file' ? 'shrink-0 text-destructive' : 'shrink-0 text-muted-foreground'} />
            <span className={`min-w-0 flex-1 truncate ${node.type === 'file' ? 'font-medium' : ''}`}>{node.label}</span>
            {node.step?.kind && <span className="shrink-0 text-xs text-muted-foreground">{node.step.kind}</span>}
          </span>
        )}
      />
    </nav>
  );
}

function findNode(nodes: FixtureTreeNode[], match: (node: FixtureTreeNode) => boolean): FixtureTreeNode | null {
  for (const node of nodes) {
    if (match(node)) return node;
    const found = findNode(node.children, match);
    if (found) return found;
  }
  return null;
}
