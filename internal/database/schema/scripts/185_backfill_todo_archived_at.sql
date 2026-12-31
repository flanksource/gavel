-- phase: post

-- Archiving used to set an issue's status to cancelled, overwriting whatever it
-- was. It now sets archived_at and leaves the status alone. An issue cancelled
-- before then was archived, so it is marked archived as of its last change. Its
-- earlier status was never recorded, so cancelled stays.
UPDATE public.todo_issues
SET archived_at = updated_at
WHERE status = 'cancelled' AND archived_at IS NULL;
