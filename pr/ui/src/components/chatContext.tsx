import type { ChatContextPickerRenderProps, ContextTypeConfig } from '@flanksource/clicky-ui/ai';
import { fetchCacheResource } from '@flanksource/clicky-ui/hooks';
import { UiChatDots, UiCheck, UiFolderGit, UiGitPr, UiRobotAi } from '@flanksource/clicky-ui/icons';
import {
  cacheContextQuery,
  createOperationsApiClient,
  OperationEntityContextPicker,
  type EntityContextCacheResource,
  type EntityContextSurfaceFilter,
  type EntityContextSurfaceIcon,
  type EntityContextExtraSource,
  type EntityContextSurfaceText,
  type OperationsApiClient,
} from '@flanksource/clicky-ui/rpc';
import { useMemo } from 'react';
import { CACHE_BASE } from '../cacheListings';
import type { PRItem, Project } from '../types';
import { prContextItem } from './chatPageContext';
import { visibleTodoParams, type TodoRow } from './todos/todoRows';

// The generated entity document (pr/ui/entity_routes.go). It is served beside
// the hand-built /api/openapi.json, which describes the /api/projects CRUD
// routes rather than the entity operations the picker lists from.
export const GAVEL_ENTITY_OPENAPI_PATH = '/api/v1/openapi.json';

export function createGavelEntityClient(fetchImpl?: typeof fetch) {
  return createOperationsApiClient({
    openApiPath: GAVEL_ENTITY_OPENAPI_PATH,
    ...(fetchImpl ? { fetch: fetchImpl } : {}),
  });
}

const gavelEntityClient = createGavelEntityClient();

// The entity surfaces a chat can attach, keyed by surface key — which is also
// the `type` of the context item a picked row becomes.
export const CHAT_CONTEXT_SURFACES = {
  todo: { label: 'TODOs', icon: UiCheck },
  project: { label: 'Projects', icon: UiFolderGit },
  comments: { label: 'Comments', icon: UiChatDots },
} as const;

// Context that is no entity surface: pull requests come from the dashboard's PR
// listing, sessions from the route.
const PAGE_CONTEXT_TYPES = {
  pr: { icon: UiGitPr },
  session: { icon: UiRobotAi },
} as const;

type ChatContextSurfaceKey = keyof typeof CHAT_CONTEXT_SURFACES;

function chatContextSurface(key: string) {
  return Object.hasOwn(CHAT_CONTEXT_SURFACES, key)
    ? CHAT_CONTEXT_SURFACES[key as ChatContextSurfaceKey]
    : undefined;
}

export const chatContextSurfaceFilter: EntityContextSurfaceFilter = surface =>
  chatContextSurface(surface.key) !== undefined;

const chatContextSurfaceLabel: EntityContextSurfaceText = surface =>
  chatContextSurface(surface.key)?.label ?? surface.title;

const chatContextSurfaceIcon: EntityContextSurfaceIcon = surface =>
  chatContextSurface(surface.key)?.icon;

export const chatContextTypeConfig: ContextTypeConfig = {
  ...Object.fromEntries(Object.entries(CHAT_CONTEXT_SURFACES).map(([key, { icon }]) => [key, { icon }])),
  ...PAGE_CONTEXT_TYPES,
  project: {
    icon: CHAT_CONTEXT_SURFACES.project.icon,
    href: item => `/projects/${encodeURIComponent(item.label)}`,
  },
};

/** One thread of the cached `comments` listing, as far as a context item reads it. */
export type CommentContextRow = { id: string; bodyMarkdown: string; status: string; path?: string; targetUri: string };

const COMMENT_LABEL_LENGTH = 80;

function commentLabel(body: string) {
  const line = body.split('\n').map(text => text.trim()).find(Boolean) ?? '';
  return line.length > COMMENT_LABEL_LENGTH ? `${line.slice(0, COMMENT_LABEL_LENGTH - 1)}…` : line;
}

/**
 * The palette searches every surface in the dashboard's cache listings rather
 * than through the entity list operations: the search reaches every cached row,
 * and a picked row attaches without a detail call. Ids are the entity ids, so a
 * pick matches what the page attached. TODOs are held for a recent window; the
 * wider search reads the rest from the database.
 */
export function chatContextCacheResources(now = Date.now()): Record<ChatContextSurfaceKey, EntityContextCacheResource> {
  const todo: EntityContextCacheResource<TodoRow> = {
    base: CACHE_BASE,
    resource: 'todos',
    searchFields: ['title', 'ref', 'shortId'],
    params: visibleTodoParams('recent', now),
    order: 'updatedAt.desc',
    widen: { label: 'Search all TODOs (slower)…', params: visibleTodoParams('all', now) },
    id: row => row.shortId ?? '',
    item: row => ({
      label: row.title || row.ref,
      fields: {
        ...(row.status ? { status: row.status } : {}),
        ...(row.priority ? { priority: row.priority } : {}),
        ...(row.ref && row.ref !== row.shortId && row.ref !== row.id ? { ref: row.ref } : {}),
      },
    }),
  };
  const project: EntityContextCacheResource<Project> = {
    base: CACHE_BASE,
    resource: 'projects',
    searchFields: ['name', 'short', 'dir'],
    order: 'name.asc',
    id: row => row.short ?? '',
    item: row => ({ label: row.name, ...(row.dir ? { fields: { dir: row.dir } } : {}) }),
  };
  const comments: EntityContextCacheResource<CommentContextRow> = {
    base: CACHE_BASE,
    resource: 'comments',
    searchFields: ['bodyMarkdown', 'path', 'targetUri'],
    order: 'updatedAt.desc',
    // The comments list operation needs a scope or path, which the table dialog cannot supply.
    browse: false,
    id: row => row.id,
    item: row => ({
      label: commentLabel(row.bodyMarkdown) || `Comment ${row.id.slice(0, 8)}`,
      fields: { status: row.status, ...(row.path ? { path: row.path } : {}) },
    }),
  };
  return { todo, project, comments };
}

const PR_SOURCE_LIMIT = 50;

const prSearch = { searchFields: ['title', 'repo', 'source', 'target'], numberFields: ['number'], order: 'updatedAt.desc' };

// prContextSource searches the dashboard's cached pull requests, which no
// entity surface lists, by title, repository, branch or number.
export const prContextSource: EntityContextExtraSource = {
  key: 'pr',
  label: 'Pull requests',
  icon: UiGitPr,
  load: async query => {
    const page = await fetchCacheResource<PRItem>({ base: CACHE_BASE, resource: 'prs', params: cacheContextQuery(prSearch, query, PR_SOURCE_LIMIT) });
    return page.rows.map(prContextItem);
  },
};

const extraSources = [prContextSource];

export type GavelContextPickerProps = ChatContextPickerRenderProps & {
  client?: OperationsApiClient;
};

/** The chat window's "Add context" palette: search TODOs, projects, comments and pull requests. */
export function GavelContextPicker({ client = gavelEntityClient, items, onAdd, onAddMany }: GavelContextPickerProps) {
  const cacheResources = useMemo(() => chatContextCacheResources(), []);
  return (
    <OperationEntityContextPicker
      client={client}
      items={items}
      onAdd={onAdd}
      onAddMany={onAddMany}
      surfaceFilter={chatContextSurfaceFilter}
      surfaceLabel={chatContextSurfaceLabel}
      surfaceIcon={chatContextSurfaceIcon}
      extraSources={extraSources}
      cacheResources={cacheResources}
    />
  );
}
