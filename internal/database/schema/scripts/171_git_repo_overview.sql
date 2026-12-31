-- phase: post
-- dependsOn: 170_git_worktree_overview.sql

-- HCL cannot declare a standalone sequence, so this script owns the one behind
-- git_repo_overview.generation.
CREATE SEQUENCE IF NOT EXISTS public.git_repo_generation_seq;

-- Fill git_repo_overview (tables/git_overviews.hcl) from the repos recorded
-- before the table and its triggers existed. Safe to run again: every repo gets
-- a new, higher generation, so a client holding an old one reloads once.
SELECT public.gavel_git_repo_overview_rebuild();
