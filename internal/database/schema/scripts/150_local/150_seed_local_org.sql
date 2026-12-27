-- phase: post

-- Local rows belong to this organization: org_id defaults to it.
INSERT INTO public.orgs (id, issuer, clerk_org_id, slug, name)
VALUES ('00000000-0000-0000-0000-000000000001', 'local', 'local', 'local', 'Local')
ON CONFLICT (id) DO NOTHING;
