import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { randomUUID } from '@flanksource/clicky-ui/utils';
import { Button, Combobox, Field, Modal } from '@flanksource/clicky-ui/components';
import { ActionError } from '@flanksource/clicky-ui/data';
import type { NativeListItem } from '@flanksource/clicky-ui/comments/gavel';
import { patchListingRows } from '../../cacheListings';
import { mutationJSON } from '../../query';
import type { Project } from '../../types';
import { meQuery } from '../oneShotQueries';
import { inputClass } from '../todos/format';
import { invalidateTodoLists } from '../todos/todoQueries';
import { useWorkspaceTodoList } from '../todos/todoRows';
import { invalidateCommentListings } from './queries';

const finishedStatuses = ['completed', 'verified', 'skipped'];

export function SendToTodoDialog({ project, ids, resendVersion, onClose, onSent }: {
  project: Project; ids: string[]; resendVersion?: number; onClose: () => void; onSent: () => void;
}) {
  const cache = useQueryClient();
  const [requestId] = useState(() => randomUUID());
  const [existing, setExisting] = useState(false);
  const [title, setTitle] = useState('');
  const [todoId, setTodoId] = useState('');
  const todos = useWorkspaceTodoList(project.dir, { enabled: existing, span: 'all' });
  const hosted = project.dir.startsWith('repo:');
  const me = useQuery({ ...meQuery(), enabled: existing && hosted });
  // In hosted mode only a todo's creator or an org admin can edit it.
  const canEdit = (createdBy?: string) =>
    !hosted || me.data?.org.role === 'org:admin' || (!!createdBy && createdBy === me.data?.user?.id);
  const options = (todos.data?.items ?? []).flatMap(todo => {
    if (!todo.id || todo.archivedAt || finishedStatuses.includes(todo.status) || !canEdit(todo.createdBy)) return [];
    return [{ value: todo.id, label: `${todo.title} · ${todo.shortId || todo.ref} · ${todo.status}` }];
  });
  const send = useMutation({
    mutationFn: () => mutationJSON<{ todoId: string; versions: Record<string, number> }>({
      url: '/api/todos/from-comments', method: 'POST', context: 'Send comments to todo',
      body: { ids, requestId, resendVersion, ...(existing ? { todoId } : { title: title.trim() }) },
    }),
    onSuccess: result => {
      // Show the committed links immediately, ahead of the comment change feed.
      patchListingRows<NativeListItem>(cache, 'comments', rows => rows.map(row => {
        const version = result.versions[row.id];
        if (version === undefined || version < row.version) return row;
        return { ...row, todoId: result.todoId, version, readVersion: row.unread ? row.readVersion : version };
      }));
      void cache.invalidateQueries({ queryKey: ['todos', 'item'] });
      void invalidateTodoLists(cache);
      onSent();
    },
    onError: () => invalidateCommentListings(cache),
  });
  const chooseDestination = (useExisting: boolean) => {
    send.reset();
    setExisting(useExisting);
  };
  const ready = existing ? options.some(todo => todo.value === todoId) : !!title.trim();
  return <Modal open title="Send to todo" onClose={() => { if (!send.isPending) onClose(); }}
    footer={<div className="flex justify-end gap-2">
      <Button variant="outline" disabled={send.isPending} onClick={onClose}>Cancel</Button>
      <Button disabled={!ready || send.isPending} loading={send.isPending} onClick={() => send.mutate()}>
        {existing ? 'Add to todo' : 'Create todo'}
      </Button>
    </div>}>
    <fieldset disabled={send.isPending} className="min-w-0 space-y-4 text-sm">
      <p>
        {ids.length} {ids.length === 1 ? 'comment' : 'comments'} from <strong>{project.name}</strong> with
        replies and attachment links. No run will start.
      </p>
      {resendVersion && <p>This replaces the thread’s link. The previous snapshot stays in its todo.</p>}
      <div className="flex flex-wrap gap-4">
        <label className="flex items-center gap-2">
          <input type="radio" name="destination" checked={!existing} onChange={() => chooseDestination(false)} />
          New todo
        </label>
        <label className="flex items-center gap-2">
          <input type="radio" name="destination" checked={existing} onChange={() => chooseDestination(true)} />
          Existing todo
        </label>
      </div>
      {!existing && <Field label="Todo title">
        <input autoFocus aria-label="Todo title" className={inputClass} value={title} onChange={e => setTitle(e.target.value)} />
      </Field>}
      {existing && <Field label="Todo">
        <Combobox ariaLabel="Todo" required placeholder="Choose a todo…" options={options}
          loading={todos.isPending} value={todoId} onChange={setTodoId} />
        {todos.error && <ActionError error={todos.error} />}
        {hosted && me.error && <ActionError error={me.error} />}
        {todos.data && (!hosted || me.data) && !options.length &&
          <p>No unfinished todos you can edit. Choose New todo instead.</p>}
      </Field>}
      {send.error && <ActionError error={send.error} />}
    </fieldset>
  </Modal>;
}
