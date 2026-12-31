import type { ArrayItemSummary, FieldTone, PreExtension } from '@flanksource/clicky-ui/components';

const KIND_TONES: Record<string, FieldTone> = {
  exec: 'slate',
  test: 'emerald',
  lint: 'amber',
  ai: 'indigo',
  pull_request: 'violet',
  query: 'sky',
};

type Step = Record<string, unknown>;

function text(value: unknown): string {
  if (Array.isArray(value)) return value.map(text).filter(Boolean).join(', ');
  return typeof value === 'string' || typeof value === 'number' ? String(value).trim() : '';
}

function firstLine(value: unknown): string {
  return text(value).split('\n')[0]?.trim() ?? '';
}

function stepKind(step: Step): string {
  return text(step.kind) || 'exec';
}

// stepDetail is what a collapsed row says the step does, by kind.
function stepDetail(kind: string, step: Step): string {
  switch (kind) {
    case 'exec':
      return firstLine(step.exec) || firstLine(step.script);
    case 'test':
      return text(step.paths) || 'all packages';
    case 'lint':
      return text(step.linters) || text(step.files) || 'all linters';
    case 'ai':
      return firstLine(step.prompt) || text((step.prompt as { name?: unknown } | undefined)?.name);
    case 'pull_request':
      return [text(step.action), text(step.url)].filter(Boolean).join(' ');
    case 'query':
      return firstLine(step.query);
    case 'http':
      return [text(step.method), text(step.url) || text(step.connection)].filter(Boolean).join(' ');
    case 'notification':
      return firstLine(step.title) || firstLine(step.message);
  }
  return '';
}

function stepBadges(step: Step): string[] {
  return [
    text(step.timeout) && `timeout ${text(step.timeout)}`,
    step.background === true && 'background',
    step.continueOnError === true && 'continue on error',
  ].filter((badge): badge is string => Boolean(badge));
}

// fixtureStepSummary is one collapsed accordion row of a
// fixture's `steps:`: titled by the step's name or id (an exec step by its
// command), coloured by kind, summarised by what the kind does.
export function fixtureStepSummary({ step, index }: { step: unknown; index: number }): ArrayItemSummary {
  if (step === null || typeof step !== 'object' || Array.isArray(step)) return { title: `Step ${index + 1}` };
  const item = step as Step;
  const kind = stepKind(item);
  const detail = stepDetail(kind, item);
  const badges = stepBadges(item);
  return {
    title: text(item.name) || text(item.id) || (kind === 'exec' && detail) || kind,
    ...(detail ? { summary: detail } : {}),
    glyph: { tone: KIND_TONES[kind] ?? 'neutral', label: kind },
    ...(badges.length > 0 ? { badges } : {}),
  };
}

// fixtureStepRows renders the fixture document's `steps` accordion rows
// with fixtureStepSummary and the kind's icon, its x-icon in the schema.
export const fixtureStepRows: PreExtension = (field) => {
  if (field.key !== 'steps' || field.kind !== 'array') return field;
  const icons = new Map((field.itemSchema?.oneOf ?? []).map(branch => [branch.properties?.kind?.const, branch['x-icon']]));
  return {
    ...field,
    itemSummary: ({ item, index }) => {
      const summary = fixtureStepSummary({ step: item, index });
      const icon = icons.get(summary.glyph?.label);
      return summary.glyph && icon ? { ...summary, glyph: { ...summary.glyph, icon } } : summary;
    },
  };
};
