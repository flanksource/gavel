import { Button } from '@flanksource/clicky-ui/components';

// InlineConfirm asks before a destructive action in the row that holds it. The pages in Clerk's
// user profile use it instead of a dialog: the profile is itself a modal, and a second dialog would
// open outside it.
export function InlineConfirm({ question, confirmLabel, pending, onConfirm, onCancel }: {
  question: string;
  confirmLabel: string;
  pending: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  return (
    <div role="group" aria-label={question} className="flex shrink-0 flex-wrap items-center justify-end gap-2">
      <span>{question}</span>
      <Button type="button" variant="outline" size="sm" autoFocus disabled={pending} onClick={onCancel}>Cancel</Button>
      <Button type="button" variant="destructive" size="sm" loading={pending} onClick={onConfirm}>{confirmLabel}</Button>
    </div>
  );
}
