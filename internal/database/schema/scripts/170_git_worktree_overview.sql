-- phase: post

-- Fill git_worktree_overview (tables/git_overviews.hcl) from the worktrees
-- recorded before the table and its triggers existed. Safe to run again: a row
-- keeps the later of its own scan time and the logged one.
SELECT public.gavel_git_worktree_overview_rebuild();
