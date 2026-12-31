import { useState } from 'react';
import { SessionInspector, SessionTail } from '@flanksource/clicky-ui/ai';
import { Button, Modal } from '@flanksource/clicky-ui/components';
import { captainSessionUrl } from '../todos/TodoSessionDetail';

function SessionDialog({ sessionId, onClose }: { sessionId: string; onClose: () => void }) {
  return (
    <Modal open onClose={onClose} title="Session" size="2xl" scrollBody={false} className="h-[85dvh]">
      <SessionInspector key={sessionId} src={captainSessionUrl(sessionId)} layout="compact" className="min-h-0 flex-1 text-xs" />
    </Modal>
  );
}

/** A running session's newest entry on one line; clicking it opens the full session. */
export function SessionTailDialog({ sessionId }: { sessionId: string }) {
  const [open, setOpen] = useState(false);
  return <>
    <button type="button" aria-haspopup="dialog" title="Open the full session" className="min-w-0 flex-1 cursor-pointer rounded text-left hover:bg-accent" onClick={() => setOpen(true)}>
      <SessionTail src={captainSessionUrl(sessionId)} />
    </button>
    {open && <SessionDialog sessionId={sessionId} onClose={() => setOpen(false)} />}
  </>;
}

/** Opens a finished run's session, which no longer has a live line to click. */
export function SessionDialogButton({ sessionId }: { sessionId: string }) {
  const [open, setOpen] = useState(false);
  return <>
    <Button variant="outline" size="sm" onClick={() => setOpen(true)}>View session</Button>
    {open && <SessionDialog sessionId={sessionId} onClose={() => setOpen(false)} />}
  </>;
}
