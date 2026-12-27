import type { JsonSchemaProperty } from '@flanksource/clicky-ui/components';

/** The span a slider covers. A file may hold more than max, unless the schema forbids it. */
export interface NumberRange { min: number; max: number; step: number; unit?: string }

const RANGES: Record<string, NumberRange> = {
  attempts: { min: 1, max: 20, step: 1 },
  factor: { min: 1, max: 10, step: 0.5, unit: '×' },
  concurrency: { min: 0, max: 16, step: 1 },
  'max-concurrent': { min: 0, max: 32, step: 1 },
  cpu: { min: 0, max: 800, step: 50, unit: '%' },
  nice: { min: -20, max: 19, step: 1 },
};

/** The range of a numeric field worth a slider, or undefined. */
export const numberRange = (name: string, field: JsonSchemaProperty): NumberRange | undefined =>
  (field.type === 'integer' || field.type === 'number' ? RANGES[name] : undefined);

/** What a typed number is, or undefined when the field cannot hold it. */
export function parseNumber(text: string, field: JsonSchemaProperty): number | undefined {
  const value = Number(text);
  if (text.trim() === '' || !Number.isFinite(value) || (field.type === 'integer' && !Number.isInteger(value))) return undefined;
  if (typeof field.minimum === 'number' && value < field.minimum) return undefined;
  if (typeof field.maximum === 'number' && value > field.maximum) return undefined;
  return value;
}

export const AGO_UNITS = ['minute', 'hour', 'day', 'week'] as const;
export type AgoUnit = typeof AGO_UNITS[number];
export interface Ago { count: number; unit: AgoUnit }

/** Reads git's own form for what HEAD was some time ago. */
export function readAgo(value: unknown): Ago | undefined {
  const [, count, unit] = /^HEAD@\{(\d+)\.(minute|hour|day|week)s?\.ago\}$/.exec(String(value ?? '')) ?? [];
  return count && unit ? { count: Number(count), unit: unit as AgoUnit } : undefined;
}

export const writeAgo = ({ count, unit }: Ago): string => `HEAD@{${count}.${unit}${count === 1 ? '' : 's'}.ago}`;
