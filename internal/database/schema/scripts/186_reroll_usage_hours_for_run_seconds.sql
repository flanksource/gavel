-- phase: post

-- Rolls every hour the compute rollups keep again, each replacing its row, so
-- every hour's run_seconds counts how long its runs ran: the next pass starts
-- from the first hour the rollups keep when no progress is recorded.
DELETE FROM public.usage_rollup_progress WHERE name = 'compute_hours';
