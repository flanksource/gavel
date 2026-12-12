/**
 * Which todos a list reads: 'recent' ones, updated within the window the
 * server holds in its cache's L0 and answers from memory, or 'all' of them,
 * which the server reads through to its database.
 */
export type TodoListSpan = 'recent' | 'all';

/** The window the server's todo cache holds: todoWindow in pr/ui/listing_todos.go. */
export const TODO_WINDOW_DAYS = 7;

const HOUR_MS = 3_600_000;

/**
 * The start of the recent window, rounded up to the hour: the query key then
 * holds for an hour, and the bound stays inside the window the server holds
 * until the next hour gives a new key.
 */
export function todoWindowStart(now: number): string {
  return new Date(Math.ceil((now - TODO_WINDOW_DAYS * 24 * HOUR_MS) / HOUR_MS) * HOUR_MS).toISOString();
}
