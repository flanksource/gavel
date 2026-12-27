/** Splits pasted or scripted text into items, a line each, without the marks of a Markdown list. */
export const itemsOf = (text: string): string[] => text.split('\n').map(line => line.replace(/^\s*(?:[-*]\s+)?(?:\[[ xX]\]\s+)?/, '').trim()).filter(Boolean);

/** Puts pasted lines in place of the selected part of item at. Undefined when they are one line, which the input takes itself. */
export function pasteItems({ items, at, start, end, text }: { items: readonly string[]; at: number; start: number; end: number; text: string }): string[] | undefined {
  const lines = itemsOf(text);
  if (lines.length < 2) return undefined;
  const item = items[at] ?? '';
  const pasted = [item.slice(0, start) + lines[0]!, ...lines.slice(1)];
  pasted[pasted.length - 1] += item.slice(end);
  return [...items.slice(0, at), ...pasted, ...items.slice(at + 1)];
}
