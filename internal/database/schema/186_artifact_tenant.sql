-- phase: post

-- The shared artifact schema leaves the tenant reference to its host.
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT FROM pg_constraint WHERE conrelid = 'artifacts'::regclass
      AND conname = 'artifacts_tenant_fk'
  ) THEN
    ALTER TABLE artifacts ADD CONSTRAINT artifacts_tenant_fk
      FOREIGN KEY (tenant_id) REFERENCES orgs(id) ON DELETE RESTRICT;
  END IF;
END
$$;
