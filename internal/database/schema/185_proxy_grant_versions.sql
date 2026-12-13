-- phase: post

CREATE SEQUENCE IF NOT EXISTS public.proxy_grant_policy_version_seq;

CREATE OR REPLACE FUNCTION public.gavel_proxy_policy_version()
RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
BEGIN
  NEW.version := nextval('public.proxy_grant_policy_version_seq');
  RETURN NEW;
END
$$;

DROP TRIGGER IF EXISTS gavel_proxy_policy_version ON public.org_proxy_policies;
CREATE TRIGGER gavel_proxy_policy_version
  BEFORE INSERT OR UPDATE ON public.org_proxy_policies
  FOR EACH ROW EXECUTE FUNCTION public.gavel_proxy_policy_version();

CREATE OR REPLACE FUNCTION public.gavel_proxy_budget_changed()
RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
BEGIN
  IF TG_OP <> 'INSERT' AND OLD.kind = 'concurrent' THEN
    UPDATE public.org_proxy_policies SET version = version WHERE org_id = OLD.org_id;
  END IF;
  IF TG_OP <> 'DELETE' AND NEW.kind = 'concurrent' AND
      (TG_OP = 'INSERT' OR OLD.kind <> 'concurrent' OR OLD.org_id IS DISTINCT FROM NEW.org_id) THEN
    UPDATE public.org_proxy_policies SET version = version WHERE org_id = NEW.org_id;
  END IF;
  RETURN NULL;
END
$$;

DROP TRIGGER IF EXISTS gavel_proxy_budget_changed ON public.org_budgets;
CREATE TRIGGER gavel_proxy_budget_changed
  AFTER INSERT OR UPDATE OR DELETE ON public.org_budgets
  FOR EACH ROW EXECUTE FUNCTION public.gavel_proxy_budget_changed();

CREATE OR REPLACE FUNCTION public.gavel_proxy_publisher_changed()
RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$
BEGIN
  UPDATE public.org_proxy_policies p SET version = p.version
    FROM public.repos r
    WHERE p.org_id = r.org_id AND (
      (TG_OP <> 'INSERT' AND r.id = OLD.repo_id)
      OR (TG_OP <> 'DELETE' AND r.id = NEW.repo_id)
    );
  RETURN NULL;
END
$$;

DROP TRIGGER IF EXISTS gavel_proxy_publisher_changed ON public.proxy_publisher_keys;
CREATE TRIGGER gavel_proxy_publisher_changed
  AFTER INSERT OR UPDATE OR DELETE ON public.proxy_publisher_keys
  FOR EACH ROW EXECUTE FUNCTION public.gavel_proxy_publisher_changed();
