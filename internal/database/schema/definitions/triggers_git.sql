CREATE TRIGGER git_worktree_overview_sync
  AFTER INSERT OR UPDATE OF status_fingerprint, status_error, status_scanned_at ON public.git_worktrees
  FOR EACH ROW EXECUTE FUNCTION public.gavel_git_worktree_overview_sync();

CREATE TRIGGER git_repo_overview_insert
  AFTER INSERT ON public.git_repos
  FOR EACH ROW EXECUTE FUNCTION public.gavel_git_repo_overview_sync();

CREATE TRIGGER git_repo_overview_update
  AFTER UPDATE OF base_branch, base_sha, current_branch, base_checked_out, refs_fingerprint, refs_scanned_at, error
  ON public.git_repos
  FOR EACH ROW EXECUTE FUNCTION public.gavel_git_repo_overview_sync();

CREATE TRIGGER git_worktree_changed_insert_delete
  AFTER INSERT OR DELETE ON public.git_worktrees
  FOR EACH ROW EXECUTE FUNCTION public.gavel_git_worktree_changed();

CREATE TRIGGER git_worktree_changed_update
  AFTER UPDATE ON public.git_worktrees
  FOR EACH ROW
  WHEN ((OLD.branch, OLD.head_sha, OLD.is_primary, OLD.detached, OLD.prunable, OLD.ordinal, OLD.last_commit_at,
         OLD.staged, OLD.unstaged, OLD."both", OLD.untracked, OLD.conflict, OLD.adds, OLD.dels, OLD.touched_at,
         OLD.files, OLD.status_error, OLD.removed_at)
        IS DISTINCT FROM
        (NEW.branch, NEW.head_sha, NEW.is_primary, NEW.detached, NEW.prunable, NEW.ordinal, NEW.last_commit_at,
         NEW.staged, NEW.unstaged, NEW."both", NEW.untracked, NEW.conflict, NEW.adds, NEW.dels, NEW.touched_at,
         NEW.files, NEW.status_error, NEW.removed_at))
  EXECUTE FUNCTION public.gavel_git_worktree_changed();

CREATE TRIGGER git_branches_changed_insert
  AFTER INSERT ON public.git_branches
  REFERENCING NEW TABLE AS changed_rows
  FOR EACH STATEMENT EXECUTE FUNCTION public.gavel_git_rows_changed();

CREATE TRIGGER git_branches_changed_update
  AFTER UPDATE ON public.git_branches
  REFERENCING NEW TABLE AS changed_rows
  FOR EACH STATEMENT EXECUTE FUNCTION public.gavel_git_rows_changed();

CREATE TRIGGER git_branches_changed_delete
  AFTER DELETE ON public.git_branches
  REFERENCING OLD TABLE AS changed_rows
  FOR EACH STATEMENT EXECUTE FUNCTION public.gavel_git_rows_changed();

CREATE TRIGGER git_range_stats_changed_insert
  AFTER INSERT ON public.git_range_stats
  REFERENCING NEW TABLE AS changed_rows
  FOR EACH STATEMENT EXECUTE FUNCTION public.gavel_git_rows_changed();
