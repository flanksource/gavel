import { useState } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { UiComment } from '@flanksource/clicky-ui/icons';
import { inputClass } from './format';

// EditActions is the shared Cancel/Save row for the inline field editors.
function EditActions({ busy, canSave, onSave, onCancel }: {
  busy: boolean;
  canSave: boolean;
  onSave: () => void;
  onCancel: () => void;
}) {
  return (
    <div className="flex justify-end gap-2">
      <Button variant="outline" onClick={onCancel} disabled={busy}>Cancel</Button>
      <Button onClick={onSave} loading={busy} disabled={!canSave}>Save</Button>
    </div>
  );
}

// TodoTitleEditor edits a todo's title inline. Controlled so the parent owns the
// draft and discards it on cancel or todo switch. Enter saves, Escape cancels.
export function TodoTitleEditor({ value, busy, onChange, onSave, onCancel }: {
  value: string;
  busy: boolean;
  onChange: (value: string) => void;
  onSave: () => void;
  onCancel: () => void;
}) {
  return (
    <div className="mt-1 space-y-2">
      <input
        className={inputClass}
        value={value}
        disabled={busy}
        // react-doctor-disable-next-line react-doctor/no-autofocus -- focus the inline editor the user just opened
        autoFocus
        onChange={e => onChange(e.currentTarget.value)}
        onKeyDown={e => {
          if (e.key === 'Enter') onSave();
          else if (e.key === 'Escape') onCancel();
        }}
        aria-label="Edit todo title"
      />
      <EditActions busy={busy} canSave={value.trim().length > 0 && !busy} onSave={onSave} onCancel={onCancel} />
    </div>
  );
}

// TodoBodyEditor edits a todo's markdown body inline.
export function TodoBodyEditor({ value, busy, onChange, onSave, onCancel }: {
  value: string;
  busy: boolean;
  onChange: (value: string) => void;
  onSave: () => void;
  onCancel: () => void;
}) {
  return (
    <section className="space-y-2 rounded-lg border border-border bg-card p-3 shadow-sm">
      <textarea
        className={`${inputClass} h-48 resize-y font-mono`}
        value={value}
        disabled={busy}
        // react-doctor-disable-next-line react-doctor/no-autofocus -- focus the inline editor the user just opened
        autoFocus
        onChange={e => onChange(e.currentTarget.value)}
        placeholder="Markdown body"
        aria-label="Edit todo body"
      />
      <EditActions busy={busy} canSave={!busy} onSave={onSave} onCancel={onCancel} />
    </section>
  );
}

// TodoCommentBox composes a comment. When the todo is closed it also offers
// "Reopen & comment", which reopens the todo and posts the comment in one go.
// While the todo's session runs, the comment is also sent to that session.
export function TodoCommentBox({
  closed,
  busy,
  sendsToSession = false,
  onComment,
}: {
  closed: boolean;
  busy: boolean;
  sendsToSession?: boolean;
  // onComment posts the comment (reopening first when reopen is true) and
  // resolves true on success so the box can clear its draft.
  onComment: (body: string, reopen: boolean) => Promise<boolean>;
}) {
  const [text, setText] = useState('');
  const trimmed = text.trim();

  async function submit(reopen: boolean) {
    if (!trimmed || busy) return;
    if (await onComment(trimmed, reopen)) setText('');
  }

  return (
    <div className="flex items-center gap-2">
      <UiComment className="shrink-0 text-lg text-muted-foreground" />
      <input
        className={inputClass}
        value={text}
        disabled={busy}
        onChange={e => setText(e.currentTarget.value)}
        onKeyDown={e => {
          if (e.key === 'Enter') {
            e.preventDefault();
            submit(false);
          }
        }}
        placeholder={sendsToSession ? 'Leave a comment — also sent to the running session…' : 'Leave a comment…'}
        aria-label="Comment body"
      />
      {closed && (
        <Button variant="outline" onClick={() => submit(true)} loading={busy} disabled={!trimmed}>
          Reopen &amp; comment
        </Button>
      )}
      <Button onClick={() => submit(false)} loading={busy} disabled={!trimmed}
        title={sendsToSession ? 'Save the comment and send it to the running session' : undefined}>
        {sendsToSession ? 'Comment & send' : 'Comment'}
      </Button>
    </div>
  );
}
