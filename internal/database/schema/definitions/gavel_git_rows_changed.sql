-- git_branches and git_range_stats: ApplyRefs replaces every branch row of a
-- repo in two statements, so these are statement-level and announce each repo
-- a statement touched once. A range is written once and never updated in a way
-- Store.Load renders (file_list is read on demand).
CREATE OR REPLACE FUNCTION public.gavel_git_rows_changed()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $$
DECLARE
  changed uuid;
BEGIN
  FOR changed IN SELECT DISTINCT repo_id FROM changed_rows ORDER BY repo_id LOOP
    PERFORM public.gavel_git_repo_changed(changed);
  END LOOP;
  RETURN NULL;
END
$$;
