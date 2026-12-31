-- Durable workflow status has exactly one writer: the Go lifecycle host's
-- OnOutcome, which records a lifecycle_outcome event alongside the status it
-- decided. The projection used to be a second writer, re-deriving status from
-- the active prompt run's terminal shape. Two writers over one column cannot
-- agree once the lifecycle is data — the projection only ever saw the hard-coded
-- 'run'/'verify' vocabulary, so a project's own step read as an unverifiable
-- run and reopened an issue the host had just verified.
--
-- What a prompt run's change projects onto its issue is therefore its activity
-- alone: the watermark advances, nothing durable moves, and transient
-- execution state is derived at read time by gavel_todo_issue_execution_state.
-- The result counts the issues whose watermark advanced.
CREATE OR REPLACE FUNCTION public.gavel_project_todo_prompt_run(p_prompt_run_id uuid)
RETURNS integer
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $$
DECLARE
  linked record;
  changed_count integer := 0;
BEGIN
  FOR linked IN
    SELECT issue.id AS issue_id, run.updated_at AS activity_at
    FROM public.todo_issues issue
    JOIN public.todo_issue_prompt_runs link
      ON link.issue_id = issue.id AND link.prompt_run_id = issue.active_prompt_run_id
    JOIN public.captain_prompt_runs run ON run.id = link.prompt_run_id
    WHERE link.prompt_run_id = p_prompt_run_id
  LOOP
    IF public.gavel_touch_todo_issue(linked.issue_id, linked.activity_at) THEN
      changed_count := changed_count + 1;
    END IF;
  END LOOP;
  RETURN changed_count;
END
$$;
