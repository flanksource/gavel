import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button, Combobox, Field, Modal } from '@flanksource/clicky-ui/components';
import { ActionError } from '@flanksource/clicky-ui/data';
import type { NativeListItem } from '@flanksource/clicky-ui/comments/gavel';
import { patchListingRows } from '../../cacheListings';
import { mutationJSON } from '../../query';
import type { Project } from '../../types';
import { inputClass } from '../todos/format';
import { invalidateTodoLists } from '../todos/todoQueries';
import { useWorkspaceTodoList } from '../todos/todoRows';
import { invalidateCommentListings } from './queries';

export function SendToTodoDialog({ project, ids, onClose, onSent }: {
  project: Project; ids: string[]; onClose: () => void; onSent: () => void;
}) {
  const cache = useQueryClient();
  const [existing, setExisting] = useState(false);
  const [title, setTitle] = useState('');
  const [todoId, setTodoId] = useState('');
  const todos = useWorkspaceTodoList(project.dir, { enabled: existing, span: 'all' });
  const options = todos.data?.items.flatMap(todo => todo.id && !todo.archivedAt
    ? [{ value: todo.id, label: `${todo.title} · ${todo.shortId || todo.ref}` }] : []) ?? [];
  const send = useMutation({
    mutationFn: () => mutationJSON<{ todoId: string }>({
      url: '/api/todos/from-comments', method: 'POST', context: 'Send comments to todo',
      body: existing ? { ids, todoId } : { ids, title: title.trim() },
    }),
    onSuccess: result => {
      // Show the committed links immediately, ahead of the comment change feed.
      const sent = new Set(ids);
      patchListingRows<NativeListItem>(cache, 'comments', rows => rows.map(row => sent.has(row.id) ? { ...row, todoId: result.todoId } : row));
      void invalidateTodoLists(cache);
      onSent();
    },
    onError: () => invalidateCommentListings(cache),
  });
  const ready = existing ? options.some(todo => todo.value === todoId) : !!title.trim();
  return <Modal open title="Send to todo" onClose={() => { if (!send.isPending) onClose(); }}
    footer={<div className="flex justify-end gap-2">
      <Button variant="outline" disabled={send.isPending} onClick={onClose}>Cancel</Button>
      <Button disabled={!ready || send.isPending} loading={send.isPending} onClick={() => send.mutate()}>{existing ? 'Add to todo' : 'Create todo'}</Button>
    </div>}>
    <fieldset disabled={send.isPending} className="min-w-0 space-y-4 text-sm">
      <p>{ids.length} {ids.length === 1 ? 'comment' : 'comments'} from <strong>{project.name}</strong> with replies and attachments. No run will start.</p>
      <div className="flex flex-wrap gap-4">
        <label className="flex items-center gap-2"><input type="radio" name="destination" checked={!existing} onChange={() => { send.reset(); setExisting(false); }} />New todo</label>
        <label className="flex items-center gap-2"><input type="radio" name="destination" checked={existing} onChange={() => { send.reset(); setExisting(true); }} />Existing todo</label>
      </div>
      {!existing && <Field label="Todo title">
        <input autoFocus aria-label="Todo title" className={inputClass} value={title} onChange={e => setTitle(e.target.value)} />
      </Field>}
      {existing && <Field label="Todo">
        <Combobox ariaLabel="Todo" required placeholder="Choose a todo…" options={options} loading={todos.isPending} value={todoId} onChange={setTodoId} />
        {todos.error && <ActionError error={todos.error} />}
        {todos.data && !options.length && <p>No todos in this project. Choose New todo instead.</p>}
      </Field>}
      {send.error && <ActionError error={send.error} />}
    </fieldset>
  </Modal>;
}
