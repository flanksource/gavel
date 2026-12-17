import { cacheResourceKey, type CacheResourcePage } from '@flanksource/clicky-ui/hooks';
import { CACHE_BASE } from '../cacheListings';
import { visibleTodoParams, workspaceTodoParams, type TodoRow } from '../components/todos/todoRows';

/** A cached todo listing page, as useCacheResource stores it. */
export function todoPage(rows: TodoRow[]): CacheResourcePage<TodoRow> {
  return { rows, total: rows.length, cursor: null };
}

/** The query key of the cached all-workspace recent todo list, as the hook builds it now. */
export function visibleTodosKey() {
  return cacheResourceKey(CACHE_BASE, 'todos', visibleTodoParams(), true);
}

/** The query key of one workspace's cached recent todo list, as the hook builds it now. */
export function workspaceTodosKey(dir: string) {
  return cacheResourceKey(CACHE_BASE, 'todos', workspaceTodoParams(dir), true);
}
