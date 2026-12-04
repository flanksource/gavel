import { useMutation, useQueryClient, type QueryClient } from '@tanstack/react-query';
import type { ModalSubmissionResult } from '@flanksource/clicky-ui/components';
import type { TodoChildDisposition, TodoItem, TodoLandResponse, TodoListResponse, TodoRunLanding, TodoRunResponse } from '../../types';
import { isProjectGitKey, queryKeys } from '../../query';
import { todoQuery } from './format';
import { HIDDEN_PROJECTS_FILTER, invalidateTodoLists, setTodoQueryData, todoQueryKeys } from './todoQueries';

export interface TodoMutationBody {
  body: BodyInit;
  headers?: HeadersInit;
}

export interface TodoUpdateMutationBody extends TodoMutationBody {
  ref: string;
}

export interface CreateTodoResponse {
  todo: TodoItem;
  run?: { status: string; sessionId?: string; promptRunId?: string; error?: string };
}

function workspaceLabel(dir: string) {
  return dir.trim() || 'the default workspace';
}

export async function todoMutationJSON<T>(url: string, init: RequestInit, context: string): Promise<T> {
  let response: Response;
  try {
    response = await fetch(url, init);
  } catch (cause) {
    if (init.signal?.aborted) throw cause;
    throw new Error(`${context}: ${cause instanceof Error ? cause.message : 'request failed'}`, { cause });
  }
  if (!response.ok) throw await todoMutationResponseError(response, context);
  if (response.status === 204) return undefined as T;
  try {
    return await response.json() as T;
  } catch (cause) {
    throw new Error(`${context}: invalid JSON response`, { cause });
  }
}

/** Carries the HTTP status so a caller can react to a specific rejection —
 *  a 409 already-linked push offers to rewrite the issue instead. */
export class TodoMutationError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
    this.name = 'TodoMutationError';
  }
}

export async function todoMutationResponseError(response: Response, context: string) {
  const jsonResponse = typeof response.clone === 'function' ? response.clone() : response;
  // Two envelopes: the hand-written todo handlers answer `{error}`, while the
  // generated entity routes answer clicky's `{code, message, trace}`. Reading
  // only the first would reduce every entity rejection — "status cannot be
  // assigned", "refs[1] duplicates refs[0]" — to a bare status code.
  const payload = await jsonResponse.json().catch(() => null) as { error?: unknown; message?: unknown } | null;
  for (const candidate of [payload?.error, payload?.message]) {
    if (typeof candidate === 'string' && candidate.trim()) {
      return new TodoMutationError(`${context}: ${candidate.trim()}`, response.status);
    }
  }
  const detail = typeof response.text === 'function' ? (await response.text().catch(() => '')).trim() : '';
  return new TodoMutationError(detail ? `${context}: ${detail}` : `${context} (${response.status})`, response.status);
}

/** Maps a create request onto a hosted modal outcome: a 4xx means the server
 *  refused the todo, anything else may have saved it, so the outcome is unknown. */
export async function createTodoSubmissionResult(create: () => Promise<CreateTodoResponse>): Promise<ModalSubmissionResult<CreateTodoResponse>> {
  try {
    return { status: 'success', value: await create() };
  } catch (cause) {
    if (cause instanceof TodoMutationError && cause.status < 500) return { status: 'rejected', error: cause.message };
    return { status: 'unknown', error: cause instanceof Error ? cause.message : 'Could not create todo' };
  }
}

export async function invalidateTodoCollections(client: QueryClient, dir: string) {
  await invalidateTodoLists(client, dir);
}

export async function setTodoCaches(client: QueryClient, dir: string, todo: TodoItem) {
  setTodoQueryData(client, dir, todo);
  await invalidateTodoCollections(client, dir);
}

export async function invalidateTodoCaches(client: QueryClient, dir: string, ref: string) {
  await Promise.all([
    client.invalidateQueries({ queryKey: todoQueryKeys.item(dir, ref), exact: true }),
    invalidateTodoCollections(client, dir),
  ]);
}

export async function invalidateTodoWorkflowCaches(client: QueryClient, dir: string, todo: TodoItem) {
  const tasks: Promise<unknown>[] = [
    setTodoCaches(client, dir, todo),
    client.invalidateQueries({ queryKey: todoQueryKeys.plan(dir, todo.ref), exact: true }),
    client.invalidateQueries({
      predicate: query => {
        if (query.queryKey[0] !== 'todos' || query.queryKey[1] !== 'session' || query.queryKey[2] !== 'detail') return false;
        const scope = query.queryKey[3];
        return typeof scope === 'object' && scope !== null && 'dir' in scope && 'ref' in scope
          && scope.dir === dir.trim() && scope.ref === todo.ref;
      },
    }),
  ];
  if (todo.sessionId) tasks.push(client.invalidateQueries({ queryKey: todoQueryKeys.sessionStats(dir, todo.sessionId), exact: true }));
  await Promise.all(tasks);
}

export function optimisticallySetTodoCaches(client: QueryClient, dir: string, todo: TodoItem) {
  const itemKey = todoQueryKeys.item(dir, todo.ref);
  const listKey = todoQueryKeys.list(dir);
  const previousItem = client.getQueryData<TodoItem>(itemKey);
  const previousList = client.getQueryData<TodoListResponse>(listKey);
  const workspaceListKey = todoQueryKeys.workspaceList(HIDDEN_PROJECTS_FILTER);
  const previousWorkspaceList = client.getQueryData<TodoListResponse>(workspaceListKey);
  setTodoQueryData(client, dir, todo);
  return () => {
    if (previousItem === undefined) client.removeQueries({ queryKey: itemKey, exact: true });
    else client.setQueryData(itemKey, previousItem);
    if (previousList === undefined) client.removeQueries({ queryKey: listKey, exact: true });
    else client.setQueryData(listKey, previousList);
    if (previousWorkspaceList === undefined) client.removeQueries({ queryKey: workspaceListKey, exact: true });
    else client.setQueryData(workspaceListKey, previousWorkspaceList);
  };
}

export async function removeTodoCaches(client: QueryClient, dir: string, ref: string) {
  client.removeQueries({ queryKey: todoQueryKeys.item(dir, ref), exact: true });
  await invalidateTodoCollections(client, dir);
}

export function useCreateTodoMutation(dir: string, context = `Failed to create todo in ${workspaceLabel(dir)}`) {
  const client = useQueryClient();
  return useMutation({
    mutationKey: ['todos', 'create', { dir: dir.trim() }],
    mutationFn: ({ body, headers }: TodoMutationBody) => todoMutationJSON<CreateTodoResponse>(
      `/api/todos/new?${todoQuery(dir)}`,
      { method: 'POST', body, headers },
      context,
    ),
    onSuccess: async ({ todo }) => {
      if (!todo?.ref) throw new Error(`${context}: response did not include the created todo`);
      client.setQueryData(todoQueryKeys.item(dir, todo.ref), todo);
      await invalidateTodoCollections(client, dir);
    },
  });
}

export function useUpdateTodoMutation(dir: string, context = 'Failed to update todo') {
  const client = useQueryClient();
  return useMutation({
    mutationKey: ['todos', 'update', { dir: dir.trim() }],
    mutationFn: ({ body, headers }: TodoUpdateMutationBody) => todoMutationJSON<TodoItem>(
      `/api/todos/item?${todoQuery(dir)}`,
      { method: 'PATCH', body, headers },
      context,
    ),
    onSuccess: todo => setTodoCaches(client, dir, todo),
  });
}

export function useDeleteTodoMutation(dir: string) {
  const client = useQueryClient();
  return useMutation({
    mutationKey: ['todos', 'archive', { dir: dir.trim() }],
    // `children` says what happens to the todo's open children. Without it the
    // server refuses (409) a parent that has any, so nothing closes silently.
    mutationFn: ({ ref, children }: { ref: string; children?: TodoChildDisposition }) => {
      const params = new URLSearchParams(todoQuery(dir));
      params.set('ref', ref);
      if (children) params.set('children', children);
      return todoMutationJSON<void>(`/api/todos/item?${params.toString()}`, { method: 'DELETE' }, `Failed to archive todo ${ref}`);
    },
    onSuccess: (_result, { ref }) => removeTodoCaches(client, dir, ref),
  });
}

/**
 * Run the definition-of-done fixture: `POST /api/todos/run` naming the `verify`
 * lifecycle step, the same endpoint every other run action posts to. The
 * recorded results are read back from the attempt list (see
 * verificationReport.ts), never from this response — a verify run answers with
 * the same bare status/message shape as a run/plan dispatch, not a payload of
 * its own.
 *
 * Shared by the Verification tab and the header's Verify phase so both post the
 * same body and invalidate the same caches — a check started from the header
 * has to land in the attempt list the tab reads, or the tab would show stale
 * evidence for a run that just happened.
 */
export function useTodoVerificationRun(dir: string, ref: string) {
  const client = useQueryClient();
  return useMutation({
    mutationKey: ['todos', 'verification', 'run', { dir: dir.trim(), ref }],
    mutationFn: ({ ref: target, spec, presets, runtimeProfile, resume, force }: { ref: string; spec: unknown; presets?: string[]; runtimeProfile?: string; resume?: boolean; force?: boolean }) => todoMutationJSON<TodoRunResponse>(
      `/api/todos/run?${todoQuery(dir)}`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ref: target, step: 'verify', presets, runtimeProfile, spec, resume, force }),
      },
      'Verification run failed',
    ),
    onSuccess: async () => {
      await invalidateTodoCaches(client, dir, ref);
      await client.invalidateQueries({ queryKey: todoQueryKeys.sessionDetail(dir, ref) });
    },
  });
}

/**
 * Interrupt one in-flight attempt.
 *
 * Keyed on the attempt's promptRunId rather than the todo, because a todo can
 * have several attempts and only the running one is stoppable.
 */
export function useTodoSessionStop(dir: string, ref: string, sessionId?: string) {
  const client = useQueryClient();
  return useMutation({
    mutationKey: ['todos', 'session', 'stop', { dir: dir.trim(), ref }],
    mutationFn: (promptRunId: string) => todoMutationJSON<{ status: string; promptRunId: string }>(
      `/api/todos/session/stop?${todoQuery(dir)}`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ref, promptRunId }),
      },
      'Could not stop the attempt',
    ),
    onSuccess: async () => {
      await Promise.all([
        invalidateTodoCollections(client, dir),
        client.invalidateQueries({ queryKey: todoQueryKeys.sessionStats(dir, sessionId ?? '') }),
        client.invalidateQueries({ queryKey: todoQueryKeys.sessionDetail(dir, ref) }),
      ]);
    },
  });
}

export interface TodoLandRequest {
  via: TodoRunLanding['via'];
  /** Opens the pull request as a draft; only meaningful with via 'pr'. */
  draft?: boolean;
  /** A hosted PR's title; the server uses the todo's when it is absent. */
  title?: string;
  /** The files the run changed that a hosted PR leaves out. */
  leaveOut?: string[];
}

/**
 * Land the todo's newest run branch: `POST /api/todos/land`, cherry-picking its
 * setup..head onto the checkout's branch (`merge`) or opening a PR (`pr`). A
 * 409 (conflict, already landed, dirty worktree, …) rejects with the server's
 * reason. A 500 may carry a landing that was recorded before its worktree
 * cleanup failed, so the attempt detail and list are refreshed on either
 * outcome, never only on success.
 */
export function useTodoLandMutation(dir: string, ref: string) {
  const client = useQueryClient();
  return useMutation({
    mutationKey: ['todos', 'land', { dir: dir.trim(), ref }],
    mutationFn: ({ via, draft, title, leaveOut }: TodoLandRequest) => todoMutationJSON<TodoLandResponse>(
      '/api/todos/land',
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          ref, dir, via,
          ...(via === 'pr' ? { draft: !!draft } : {}),
          ...(title ? { title } : {}),
          ...(leaveOut?.length ? { leaveOut } : {}),
        }),
      },
      via === 'merge' ? `Could not merge the run of todo ${ref}` : `Could not open a PR for the run of todo ${ref}`,
    ),
    // Landing moves the checkout and removes the run's worktree, so every
    // project's git state shown elsewhere is refetched too. A pull request it
    // opens becomes the todo's PR when it has none, so its PR links change.
    onSettled: () => Promise.all([
      invalidateTodoCaches(client, dir, ref),
      client.invalidateQueries({ queryKey: todoQueryKeys.sessionDetail(dir, ref) }),
      client.invalidateQueries({ queryKey: todoQueryKeys.landPlan(dir, ref) }),
      client.invalidateQueries({ queryKey: queryKeys.todoPRLinks(dir, ref) }),
      client.invalidateQueries({ queryKey: queryKeys.projectGitSummary() }),
      client.invalidateQueries({ predicate: query => isProjectGitKey(query.queryKey) }),
    ]),
  });
}

/**
 * Take files out of the pull request open from a hosted todo's run branch:
 * `POST /api/todos/pr/remove-files`, which puts them back on the branch as they
 * were where it left its base. The landing plan, which lists the pull request's
 * files, is refetched either way.
 */
export function useTodoRemovePRFilesMutation(dir: string, ref: string) {
  const client = useQueryClient();
  return useMutation({
    mutationKey: ['todos', 'pr', 'remove-files', { dir: dir.trim(), ref }],
    mutationFn: (paths: string[]) => todoMutationJSON<{ head: string }>(
      '/api/todos/pr/remove-files',
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ref, dir, paths }),
      },
      `Could not remove files from the pull request of todo ${ref}`,
    ),
    onSettled: () => client.invalidateQueries({ queryKey: todoQueryKeys.landPlan(dir, ref) }),
  });
}

export interface GithubPushResponse {
  todo: TodoItem;
  repo: string;
  number: number;
  url: string;
  alias: string;
  /** True when the push rewrote an existing issue instead of opening one. */
  updated: boolean;
}

export interface GithubPushRequest {
  ref: string;
  /** Opens a second issue for an already-linked todo. */
  force?: boolean;
  /** Rewrites the issue the todo is already linked to. */
  update?: boolean;
  /** Rewrites and links one specific issue: 123, owner/repo#123, or its URL. */
  issue?: string;
}

export function useGithubPushTodoMutation(dir: string) {
  const client = useQueryClient();
  return useMutation({
    mutationKey: ['todos', 'github', 'push', { dir: dir.trim() }],
    mutationFn: ({ ref, force, update, issue }: GithubPushRequest) => todoMutationJSON<GithubPushResponse>(
      '/api/todos/github',
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ref, dir, force, update, issue }),
      },
      update || issue ? `Failed to update todo ${ref} on GitHub` : `Failed to push todo ${ref} to GitHub`,
    ),
    onSuccess: async ({ todo }) => {
      await setTodoCaches(client, dir, todo);
    },
  });
}

export function useTransferTodoMutation() {
  const client = useQueryClient();
  return useMutation({
    mutationKey: ['todos', 'transfer'],
    mutationFn: ({ ref, fromDir, toDir }: { ref: string; fromDir: string; toDir: string }) => todoMutationJSON<CreateTodoResponse>(
      '/api/todos/transfer',
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ref, fromDir, toDir }),
      },
      `Failed to move todo ${ref} to ${workspaceLabel(toDir)}`,
    ),
    onSuccess: async ({ todo }, { ref, fromDir, toDir }) => {
      client.removeQueries({ queryKey: todoQueryKeys.item(fromDir, ref), exact: true });
      client.setQueryData(todoQueryKeys.item(toDir, todo.ref), todo);
      await Promise.all([invalidateTodoCollections(client, fromDir), invalidateTodoCollections(client, toDir)]);
    },
  });
}
