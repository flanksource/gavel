-- phase: pre

-- An organization's model keys are named, several per provider, one of them the key its runs use.
-- A database keyed by (org_id, provider) gets an id for each key, its kind's label (as
-- modelkeys.Kinds names it) for its name, and the key as the one its runs use, before Atlas
-- moves the primary key to id and adds the name and in-use indexes.
DO $$
BEGIN
  IF to_regclass('public.org_model_keys') IS NOT NULL AND NOT EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_schema = 'public' AND table_name = 'org_model_keys' AND column_name = 'name'
  ) THEN
    ALTER TABLE public.org_model_keys ADD COLUMN id uuid NOT NULL DEFAULT gen_random_uuid();
    ALTER TABLE public.org_model_keys ADD COLUMN name text;
    UPDATE public.org_model_keys SET name = CASE kind
      WHEN 'anthropic-api-key' THEN 'Anthropic API key'
      WHEN 'claude-code-oauth-token' THEN 'Claude Code OAuth token'
      ELSE kind
    END;
    ALTER TABLE public.org_model_keys ALTER COLUMN name SET NOT NULL;
    ALTER TABLE public.org_model_keys ADD COLUMN in_use boolean NOT NULL DEFAULT true;
    ALTER TABLE public.org_model_keys ALTER COLUMN in_use SET DEFAULT false;
    ALTER TABLE public.org_model_keys DROP CONSTRAINT org_model_keys_pkey;
    ALTER TABLE public.org_model_keys ADD PRIMARY KEY (id);
  END IF;
END
$$;
