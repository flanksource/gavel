import { Badge } from '@flanksource/clicky-ui/data';
import type { SettingsLayer } from '../provenance';

// LayerBadge is the small provenance pill shown next to a field label — it names
// the config layer whose value is currently in effect for that field.
export function LayerBadge({ layer }: { layer: SettingsLayer }) {
  return (
    <span title={`Value set in the ${layer} layer`} className="ml-2 shrink-0">
      <Badge size="xs" className="font-mono tracking-wide">{layer}</Badge>
    </span>
  );
}
