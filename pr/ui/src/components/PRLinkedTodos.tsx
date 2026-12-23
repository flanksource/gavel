import { useQuery } from '@tanstack/react-query';
import { providerIcon, providerIconColor } from '@flanksource/clicky-ui/chat';
import { cn } from '@flanksource/clicky-ui/utils';
import { buildRoute, emptyRouteState } from '../routes';
import type { PRLinkedTodo, PRLinkedTodoRuntime, TodoRunEffort } from '../types';
import { StatusIcon } from './todos/format';
import { shortTodoRunModelName } from './todos/run';
import { todoRunEffortPresentation } from './todos/TodoRunEffortBadge';
import { TodoRouteLink } from './todos/TodoChildren';
import { prLinkedTodosQueryOptions } from './todos/todoLinkQueries';

const TITLE_CLASS = 'min-w-0 flex-1 basis-40 truncate text-sm font-medium text-foreground hover:underline';

// The todos that point at this pull request, whether they implement it or only
// relate to it, and who linked them. Draws nothing when there are none, so a PR
// nobody tracks keeps its page unchanged. A todo that has run opens its agent
// session; one that never ran opens the todo itself.
export function PRLinkedTodos({ prUrl, linkedTodos, onOpenTodo }: { prUrl: string; linkedTodos?: PRLinkedTodo[]; onOpenTodo?: (ref: string) => void }) {
  const { data, error } = useQuery({ ...prLinkedTodosQueryOptions(prUrl), enabled: linkedTodos === undefined });
  if (linkedTodos === undefined && error) return <p className="mt-4 text-xs text-red-600">{error.message}</p>;
  const todos = linkedTodos ?? data ?? [];
  if (todos.length === 0) return null;
  return (
    <section className="mt-4">
      <div className="mb-2 flex items-center justify-between border-b border-border pb-1">
        <h3 className="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Linked TODOs</h3>
      </div>
      <ul className="divide-y divide-border">
        {todos.map(todo => {
          const todoRef = todo.shortId || todo.id;
          return (
            <li key={todo.id} className="flex flex-wrap items-center gap-x-2 gap-y-1 py-1.5 text-xs">
              <StatusIcon status={todo.status} />
              {todo.sessionId ? (
                <>
                  <a
                    href={buildRoute({ ...emptyRouteState(), tab: 'sessions', selectedPath: todo.sessionId })}
                    data-app-link=""
                    className={TITLE_CLASS}
                    title={`Open the session for ${todo.title}`}
                  >
                    {todo.title}
                  </a>
                  <TodoRouteLink todoRef={todoRef} onOpen={onOpenTodo} title={`Open todo ${todoRef}`} className="shrink-0 font-mono text-[11px] text-muted-foreground hover:underline">
                    {todoRef}
                  </TodoRouteLink>
                </>
              ) : (
                <TodoRouteLink todoRef={todoRef} onOpen={onOpenTodo} title={todo.title} className={TITLE_CLASS}>
                  {todo.title}
                </TodoRouteLink>
              )}
              {todo.runtime && <LinkedTodoRuntime runtime={todo.runtime} />}
              {todo.relation !== 'implements' && (
                <span className="shrink-0 rounded border border-border bg-muted px-1.5 py-0.5 text-[10px] uppercase tracking-wide text-muted-foreground">{todo.relation}</span>
              )}
              <span className="text-[11px] text-muted-foreground" title={`Linked by ${todo.source}`}>{todo.source}</span>
            </li>
          );
        })}
      </ul>
    </section>
  );
}

// Provider icon, short model name and effort icon of the todo's latest run.
function LinkedTodoRuntime({ runtime }: { runtime: PRLinkedTodoRuntime }) {
  const { provider, model, effort } = runtime;
  const ProviderGlyph = provider ? providerIcon(provider) : undefined;
  const EffortGlyph = effort ? todoRunEffortPresentation(effort as TodoRunEffort).icon : undefined;
  return (
    <span
      className="inline-flex shrink-0 items-center gap-1 text-[11px] text-muted-foreground"
      title={[provider, model, effort && `effort ${effort}`].filter(Boolean).join(' · ')}
    >
      {ProviderGlyph && <ProviderGlyph className={cn('size-3.5', providerIconColor(provider!))} aria-label={provider} />}
      {model && shortTodoRunModelName(model)}
      {EffortGlyph && <EffortGlyph className="size-3.5" aria-label={`Effort ${effort}`} />}
    </span>
  );
}
