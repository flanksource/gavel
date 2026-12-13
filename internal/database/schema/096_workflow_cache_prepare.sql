-- phase: pre

-- The scoped key requires a repository. Preserve older rows with no repository
-- under the empty repository and read scope, which current readers never request.
DO $$
BEGIN
  IF to_regclass('public.workflow_run_caches') IS NOT NULL THEN
    UPDATE public.workflow_run_caches SET repo = '' WHERE repo IS NULL;
  END IF;
END
$$;
