// The dashboard's mutations: marking PRs seen, refreshing, pausing, search configuration, and
// hiding projects, GitHub orgs and hosted repository owners through the user's filters.
import { useCallback, useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { HIDDEN_GITHUB_ORGS_FILTER, HIDDEN_REPO_OWNERS_FILTER, type UserFilter } from './components/oneShotQueries';
import { HIDDEN_PROJECTS_FILTER, invalidateTodoLists } from './components/todos/todoQueries';
import { invalidateListing } from './cacheListings';
import { invalidateProjects } from './projectRows';
import { mutationJSON, queryKeys } from './query';
import type { PRItem, SearchConfig, Snapshot } from './types';
import { prKey } from './utils';

export interface AppMutations {
  error: string;
  markSeen: (pr: PRItem) => void;
  refresh: () => void;
  refreshing: boolean;
  togglePause: () => void;
  saveConfig: (config: SearchConfig) => void;
  setIncludeBots: (include: boolean) => void;
  setShowClosed: (show: boolean) => void;
  // dir is the project's workspace root: the value stored in the hidden-projects filter.
  setProjectHidden: (change: { dir: string; hidden: boolean }) => void;
  setOrgHidden: (change: { login: string; hidden: boolean }) => void;
  /** Hides or shows every repository of a hosted organization's owner, as host/owner. */
  setOwnerHidden: (change: { owner: string; hidden: boolean }) => void;
}

export function useAppMutations(): AppMutations {
  const queryClient = useQueryClient();
  const [error, setError] = useState('');
  const clearError = useCallback(() => setError(''), []);
  const setSnapshot = useCallback((updater: (current: Snapshot) => Snapshot) => {
    queryClient.setQueryData<Snapshot>(queryKeys.prSnapshot(), current => current ? updater(current) : current);
  }, [queryClient]);
  const reportError = useCallback((cause: unknown) => {
    setError(cause instanceof Error ? cause.message : 'Application mutation failed');
  }, []);

  const seenMutation = useMutation({
    mutationFn: (pr: PRItem) => mutationJSON({
      url: '/api/prs/seen',
      method: 'POST',
      body: { repo: pr.repo, number: pr.number },
      context: 'Mark pull request seen',
    }),
    onMutate: async pr => {
      clearError();
      await queryClient.cancelQueries({ queryKey: queryKeys.prSnapshot(), exact: true });
      const key = prKey(pr);
      const wasUnread = !!queryClient.getQueryData<Snapshot>(queryKeys.prSnapshot())?.unread?.[key];
      setSnapshot(current => {
        if (!current.unread?.[key]) return current;
        const unread = { ...current.unread };
        delete unread[key];
        return { ...current, unread };
      });
      return { key, wasUnread };
    },
    onError: (cause, _pr, context) => {
      if (context?.wasUnread) {
        setSnapshot(current => ({ ...current, unread: { ...current.unread, [context.key]: true } }));
      }
      reportError(cause);
    },
  });
  const refreshMutation = useMutation({
    mutationFn: () => mutationJSON({
      url: '/api/prs/refresh',
      method: 'POST',
      context: 'Refresh pull requests',
    }),
    onMutate: clearError,
    onSuccess: async () => queryClient.invalidateQueries({ queryKey: queryKeys.prSnapshot(), exact: true }),
    onError: reportError,
  });
  // react-doctor-disable-next-line react-doctor/query-mutation-missing-invalidation -- onSuccess writes the server-echoed flag into the prSnapshot cache via setSnapshot (setQueryData); the SSE stream pushes the rest
  const pauseMutation = useMutation({
    mutationFn: async () => requireBoolean(
      await mutationJSON({ url: '/api/prs/pause', method: 'POST', context: 'Toggle pull request polling' }),
      'paused',
      'Toggle pull request polling',
    ),
    onMutate: clearError,
    onSuccess: paused => setSnapshot(current => ({ ...current, paused })),
    onError: reportError,
  });
  const configMutation = useMutation({
    mutationFn: async (config: SearchConfig) => requireConfig(
      await mutationJSON({ url: '/api/config', method: 'POST', body: config, context: 'Save pull request config' }),
    ),
    onMutate: async config => {
      clearError();
      await queryClient.cancelQueries({ queryKey: queryKeys.prSnapshot(), exact: true });
      await queryClient.cancelQueries({ queryKey: queryKeys.config(), exact: true });
      const previous = queryClient.getQueryData<SearchConfig>(queryKeys.config()) ?? queryClient.getQueryData<Snapshot>(queryKeys.prSnapshot())?.config;
      queryClient.setQueryData(queryKeys.config(), config);
      setSnapshot(current => ({ ...current, config }));
      return { previous };
    },
    onSuccess: config => {
      queryClient.setQueryData(queryKeys.config(), config);
      setSnapshot(current => ({ ...current, config }));
    },
    onError: (cause, _config, context) => {
      if (context?.previous) {
        queryClient.setQueryData(queryKeys.config(), context.previous);
        setSnapshot(current => ({ ...current, config: context.previous! }));
      } else {
        queryClient.removeQueries({ queryKey: queryKeys.config(), exact: true });
      }
      reportError(cause);
    },
  });
  // react-doctor-disable-next-line react-doctor/query-mutation-missing-invalidation -- onSuccess writes the server-echoed flag into the prSnapshot cache via setSnapshot (setQueryData); the SSE stream pushes the rest
  const botsMutation = useMutation({
    mutationFn: async (include: boolean) => requireBoolean(
      await mutationJSON({
        url: '/api/prs/bots',
        method: 'POST',
        body: { include },
        context: 'Update bot pull request visibility',
      }),
      'includeBots',
      'Update bot pull request visibility',
    ),
    onMutate: clearError,
    onSuccess: includeBots => setSnapshot(current => ({ ...current, includeBots })),
    onError: reportError,
  });
  // react-doctor-disable-next-line react-doctor/query-mutation-missing-invalidation -- onSuccess writes the server-echoed flag into the prSnapshot cache via setSnapshot (setQueryData); the SSE stream pushes the rest
  const closedMutation = useMutation({
    mutationFn: async (show: boolean) => requireBoolean(
      await mutationJSON({
        url: '/api/prs/closed',
        method: 'POST',
        body: { show },
        context: 'Update closed pull request visibility',
      }),
      'showClosed',
      'Update closed pull request visibility',
    ),
    onMutate: clearError,
    onSuccess: showClosed => setSnapshot(current => ({ ...current, showClosed })),
    onError: reportError,
  });
  // Hiding is membership in a named server-side filter: hide adds the value,
  // show removes it. Everything derived from a filter (the project list's
  // `hidden` flag, the flat todos list, the org chooser) is refetched after.
  const filterValueMutation = useMutation({
    mutationFn: ({ filter, value, hidden, context }: { filter: string; value: string; hidden: boolean; context: string }) =>
      mutationJSON<UserFilter>({
        url: `/api/filters/${encodeURIComponent(filter)}/values`,
        method: hidden ? 'POST' : 'DELETE',
        body: { value },
        context,
      }),
    onMutate: clearError,
    onSuccess: async () => {
      await Promise.all([
        // `hidden` is per caller, so the listings' change feed (which reports
        // changes to the shared rows) does not announce it.
        invalidateProjects(queryClient),
        queryClient.invalidateQueries({ queryKey: queryKeys.projectGitSummary(), exact: true }),
        queryClient.invalidateQueries({ queryKey: queryKeys.filters() }),
        invalidateTodoLists(queryClient),
        queryClient.invalidateQueries({ queryKey: queryKeys.orgs() }),
        // A hosted member's PR list leaves out the repositories they hide.
        queryClient.invalidateQueries({ queryKey: queryKeys.prSnapshot(), exact: true }),
        invalidateListing(queryClient, 'prs'),
        // So does the Runs page.
        queryClient.invalidateQueries({ queryKey: queryKeys.sandboxRuns() }),
      ]);
    },
    onError: reportError,
  });
  const setProjectHidden = useCallback(({ dir, hidden }: { dir: string; hidden: boolean }) => filterValueMutation.mutate({
    filter: HIDDEN_PROJECTS_FILTER, value: dir, hidden, context: 'Update project visibility',
  }), [filterValueMutation.mutate]);
  const setOrgHidden = useCallback(({ login, hidden }: { login: string; hidden: boolean }) => filterValueMutation.mutate({
    filter: HIDDEN_GITHUB_ORGS_FILTER, value: login, hidden, context: 'Update organization visibility',
  }), [filterValueMutation.mutate]);
  const setOwnerHidden = useCallback(({ owner, hidden }: { owner: string; hidden: boolean }) => filterValueMutation.mutate({
    filter: HIDDEN_REPO_OWNERS_FILTER, value: owner, hidden, context: 'Update repository owner visibility',
  }), [filterValueMutation.mutate]);

  return {
    error,
    markSeen: seenMutation.mutate,
    refresh: refreshMutation.mutate,
    refreshing: refreshMutation.isPending,
    togglePause: pauseMutation.mutate,
    saveConfig: configMutation.mutate,
    setIncludeBots: botsMutation.mutate,
    setShowClosed: closedMutation.mutate,
    setProjectHidden,
    setOrgHidden,
    setOwnerHidden,
  };
}

function requireBoolean(payload: unknown, field: string, context: string): boolean {
  if (!payload || typeof payload !== 'object' || !(field in payload) || typeof payload[field as keyof typeof payload] !== 'boolean') {
    throw new Error(`${context}: invalid response`);
  }
  return payload[field as keyof typeof payload] as boolean;
}

function requireConfig(payload: unknown): SearchConfig {
  if (!payload || typeof payload !== 'object' || !('repos' in payload) || !Array.isArray(payload.repos)) {
    throw new Error('Save pull request config: invalid response');
  }
  return payload as SearchConfig;
}
