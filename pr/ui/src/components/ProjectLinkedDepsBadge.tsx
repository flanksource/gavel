import { Badge } from '@flanksource/clicky-ui/data';
import type { ProjectFileStatus } from './ProjectStatusView';

export function ProjectLinkedDepsBadge({ file }: { file: ProjectFileStatus }) {
  if (!file.linkedDependencies?.length) return null;
  const details = file.linkedDependencies.map(dep => `${dep.name} → ${dep.target}`).join('\n');
  return (
    <Badge tone="warning" size="xs" className="shrink-0">
      <span title={`Cannot commit dependencies linked outside this repository.\n${details}`}>Linked dependencies</span>
    </Badge>
  );
}
