-- phase: post

-- Local upgrades need an owner for pre-tenancy rows before 151 installs FKs.
INSERT INTO public.orgs (id, issuer, clerk_org_id, slug, name)
VALUES ('00000000-0000-0000-0000-000000000001', 'local', 'local', 'local', 'Local')
ON CONFLICT (id) DO NOTHING;
