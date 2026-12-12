import type { ChatContextItem } from '@flanksource/clicky-ui/ai';
import { entityContextItemID } from '@flanksource/clicky-ui/rpc';
import type { PRItem, Project } from '../types';
import type { TodoItem } from '../types/todos';
import type { RouteState } from '../routes';

// The entity surface keys the generated /api/v1 document registers (see
// pr/ui/entity_routes.go). Page context reuses the picker's item ids so a record
// the page attached shows as "Attached" in the picker and is never added twice.
export const PROJECT_SURFACE = 'project';
export const TODO_SURFACE = 'todo';
export const COMMENT_SURFACE = 'comments';

export function prContextItem(pr: PRItem): ChatContextItem {
  return {
    id: `pr:${pr.repo}#${pr.number}`,
    type: 'pr',
    label: pr.title,
    fields: {
      repo: pr.repo,
      number: String(pr.number),
      ...(pr.source && pr.target ? { branch: `${pr.source} → ${pr.target}` } : {}),
      ...(pr.state ? { state: pr.state } : {}),
    },
    payload: { repo: pr.repo, number: pr.number, url: pr.url },
  };
}

function projectContextItem(project: Project | undefined, name: string, ref: string): ChatContextItem {
  const id = project?.short || name;
  return {
    id: entityContextItemID(PROJECT_SURFACE, id),
    type: PROJECT_SURFACE,
    label: project?.name ?? name,
    fields: {
      ...(project?.dir ? { dir: project.dir } : {}),
      ...(ref ? { ref } : {}),
    },
    payload: { surfaceKey: PROJECT_SURFACE, id, ...(project ? { record: project } : {}) },
  };
}

// The todo entity addresses a TODO by its short display id (todos/entity
// Summary.ID), so the page item matches the row the picker lists.
function todoContextItem(ref: string, todo: TodoItem | undefined): ChatContextItem {
  const id = todo?.shortId || ref;
  return {
    id: entityContextItemID(TODO_SURFACE, id),
    type: TODO_SURFACE,
    label: todo?.title || ref,
    fields: {
      ...(todo?.status ? { status: todo.status } : {}),
      ...(todo?.priority ? { priority: todo.priority } : {}),
      ...(todo?.ref && todo.ref !== id && todo.ref !== todo.id ? { ref: todo.ref } : {}),
    },
    payload: { surfaceKey: TODO_SURFACE, id, ...(todo ? { record: todo } : {}) },
  };
}

export type ChatPageContextInput = {
  route: Pick<RouteState, 'tab' | 'selectedPath' | 'scopeProject' | 'projectRef'>;
  pr: PRItem | null;
  // The todos the dashboard has loaded; the selected one supplies the title.
  todos: TodoItem[];
  projects: Project[];
};

// chatPageContextItems is what the page in view is about: the selected PR,
// project, TODO, comment or session, else the dashboard's scoped project. The
// assistant attaches it when it opens, so a question starts grounded in the page.
export function chatPageContextItems({ route, pr, todos, projects }: ChatPageContextInput): ChatContextItem[] {
  const { tab, selectedPath, scopeProject, projectRef } = route;
  const findProject = (name: string) => projects.find(p => p.name === name || p.short === name);
  const scoped = scopeProject ? [projectContextItem(findProject(scopeProject), scopeProject, '')] : [];
  if (!selectedPath) return scoped;
  switch (tab) {
    case 'prs':
      return pr ? [prContextItem(pr), ...scoped] : scoped;
    case 'projects':
      return [projectContextItem(findProject(selectedPath), selectedPath, projectRef)];
    case 'todos':
      if (selectedPath === 'new') return scoped;
      return [
        todoContextItem(selectedPath, todos.find(t => t.ref === selectedPath || t.id === selectedPath || t.shortId === selectedPath)),
        ...scoped,
      ];
    case 'comments':
      return [{
        id: entityContextItemID(COMMENT_SURFACE, selectedPath),
        type: COMMENT_SURFACE,
        label: `Comment ${selectedPath.slice(0, 8)}`,
        payload: { surfaceKey: COMMENT_SURFACE, id: selectedPath },
      }, ...scoped];
    case 'sessions':
      return [{
        id: `session:${selectedPath}`,
        type: 'session',
        label: `Session ${selectedPath.slice(0, 8)}`,
        fields: { id: selectedPath },
        payload: { id: selectedPath },
      }, ...scoped];
    default:
      return scoped;
  }
}
