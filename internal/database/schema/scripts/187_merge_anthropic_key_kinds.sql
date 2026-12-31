-- phase: post

-- An Anthropic service account key is an Anthropic API key: modelkeys.Kinds has one kind for
-- every Console key, which the gateway sends the same way.
UPDATE public.org_model_keys SET kind = 'anthropic-api-key' WHERE kind = 'anthropic-service-account-key';
