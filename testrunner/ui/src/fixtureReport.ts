type Values = Record<string, unknown>;
export const REPORT_FORMATS = [
  { id: 'html', label: 'Web page (HTML)', description: 'One file that opens in a browser.' },
  { id: 'pdf', label: 'PDF', description: 'Pages to print or send.' },
  { id: 'png', label: 'Image (PNG)', description: 'A picture of the report.' },
];
/** The options facet documents for each format, which its settings suggest. Any other can be typed. */
export const FORMAT_OPTIONS: Record<string, string[]> = {
  html: ['inline', 'theme', 'cssScope', 'lint'],
  pdf: ['pageSize', 'landscape', 'marginTop', 'marginBottom', 'marginLeft', 'marginRight', 'header', 'footer', 'theme', 'embedFormat', 'embedSize', 'debug', 'lint'],
  png: ['width', 'height', 'viewport', 'selector', 'autocrop', 'autocropPadding', 'theme', 'lint'],
};
const IDS = REPORT_FORMATS.map(format => format.id);
const asValues = (value: unknown): Values => (value !== null && typeof value === 'object' && !Array.isArray(value) ? value as Values : {});

export interface Report { formats: string[]; shared: Values; own: Record<string, Values> }

/** Reads a report's formats and the options each has, apart from those they share. */
export function readReport(step: Values): Report {
  const formats = Array.isArray(step.formats) ? step.formats.map(String) : typeof step.format === 'string' ? [step.format] : [];
  const options = asValues(step.options);
  return {
    formats,
    shared: Object.fromEntries(Object.entries(options).filter(([key]) => !IDS.includes(key))),
    own: Object.fromEntries(IDS.filter(id => options[id] !== undefined).map(id => [id, asValues(options[id])])),
  };
}

/** Writes a report back. Options go with their format: a step fails on those of one it does not render. */
export function writeReport(step: Values, { formats, shared, own }: Report): Values {
  const { format, formats: _formats, options: _options, ...rest } = step;
  const chosen = IDS.filter(id => formats.includes(id));
  const options = { ...shared, ...Object.fromEntries(chosen.filter(id => Object.keys(own[id] ?? {}).length > 0).map(id => [id, own[id]])) };
  return {
    ...rest,
    ...(chosen.length === 0 ? {} : chosen.length === 1 && format !== undefined ? { format: chosen[0] } : { formats: chosen }),
    ...(Object.keys(options).length > 0 ? { options } : {}),
  };
}

/** An option's text as the value it stands for: true, false, a number, or itself. */
export function optionValue(text: string): unknown {
  if (text === 'true' || text === 'false') return text === 'true';
  return /^-?\d+(\.\d+)?$/.test(text) && String(Number(text)) === text ? Number(text) : text;
}
