import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Button, Select } from '@flanksource/clicky-ui/components';
import { providerIcon } from '@flanksource/clicky-ui/chat';
import type { RuntimeAvailability, SpecRuntimeMode } from '@flanksource/clicky-ui/ai';
import { UiRefresh, UiSparkles } from '@flanksource/clicky-ui/icons';
import { fetchJSON, mutationJSON } from '../../query';
import type { TodoRunEffort } from '../../types';
import { localProviderSetup } from './ProviderSetupLink';

type Effort = TodoRunEffort | '';
type Model = { id: string; efforts?: TodoRunEffort[] };
type Mode = {
  mode: SpecRuntimeMode;
  keyless: boolean;
  availability: RuntimeAvailability;
  defaultModel?: string;
  models: Model[];
};
type Defaults = { mode: SpecRuntimeMode; model: string; effort: Effort };
type Provider = { provider: string; family: string; defaults: Defaults; modes: Mode[] };
type Catalog = { defaultProvider: string; providers: Provider[] };
type Step = 'Provider' | 'Access' | 'Defaults' | 'Review' | 'Saved';
const steps: Step[] = ['Provider', 'Access', 'Defaults', 'Review'];
const modeLabel: Record<SpecRuntimeMode, string> = { api: 'API', agent: 'Agent', cli: 'CLI', cmux: 'cmux' };

function familyLabel(family: string) {
  return family === 'deepseek' ? 'DeepSeek' : family.charAt(0).toUpperCase() + family.slice(1);
}

export function ProviderSetupPage() {
  if (!localProviderSetup()) return <main className="p-6">Open Gavel on localhost to configure providers.</main>;
  return <ProviderWizard />;
}

function ProviderWizard() {
  const catalog = useQuery({
    queryKey: ['settings', 'providers'],
    queryFn: ({ signal }) => fetchJSON<Catalog>({ url: '/api/settings/providers', signal, context: 'Load providers' }),
    refetchOnWindowFocus: false,
  });
  const [selected, setSelected] = useState(() => new URLSearchParams(window.location.search).get('provider'));
  const provider = catalog.data?.providers.find(p => p.provider === selected);
  const [step, setStep] = useState<Step>(selected ? 'Access' : 'Provider');
  const pick = (next: string | null) => {
    setSelected(next);
    setStep(next ? 'Access' : 'Provider');
    window.history.replaceState(null, '', next ? '/settings/providers?provider=' + encodeURIComponent(next) : '/settings/providers');
  };

  return (
    <main className="h-dvh overflow-auto bg-muted/30 px-4 py-8 text-sm text-foreground">
      <div className="mx-auto max-w-2xl space-y-5">
        <a href="/projects" className="text-xs font-medium text-muted-foreground hover:underline">← Gavel projects</a>
        <header className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-tight">Provider setup</h1>
          <p className="text-muted-foreground">Shared across local projects. Project and prompt overrides still apply.</p>
        </header>
        <ol className="grid grid-cols-4 gap-2" aria-label="Setup progress">
          {steps.map((title, i) => (
            <li key={title} aria-current={title === step ? 'step' : undefined}
              className={'border-t-2 pt-2 text-xs font-medium ' +
                (step === 'Saved' || i <= steps.indexOf(step) ? 'border-primary text-primary' : 'border-border text-muted-foreground')}>
              {i + 1}. {title}
            </li>
          ))}
        </ol>
        <section className="space-y-5 rounded-xl border border-border bg-background p-5 shadow-sm">
          {catalog.isPending && <p role="status">Checking local providers…</p>}
          {catalog.error && <div role="alert" className="text-destructive">{catalog.error.message}
            <Button variant="ghost" disabled={catalog.isFetching} onClick={() => catalog.refetch()}>Retry</Button>
          </div>}
          {catalog.data && (!provider || step === 'Provider' ? (
            <>
              <h2 className="text-lg font-semibold">Choose a provider</h2>
              {selected && !provider && <p role="alert">Unknown provider “{selected}”. Choose a provider below.</p>}
              {!catalog.data.providers.length && <p role="alert">No providers were reported.</p>}
              <div className="grid gap-3 sm:grid-cols-2">
                {catalog.data.providers.map(p => {
                  const Icon = providerIcon(p.provider) ?? UiSparkles;
                  return (
                    <button key={p.provider} type="button" onClick={() => pick(p.provider)}
                      className="flex items-center gap-3 rounded-lg border border-border p-4 text-left hover:border-primary hover:bg-muted/50">
                      <Icon className="size-6" />
                      <span className="flex-1 font-medium">{familyLabel(p.family)}
                        <span className="block text-xs font-normal text-muted-foreground">{p.modes.map(m => modeLabel[m.mode]).join(' · ')}</span>
                      </span>
                      {p.provider === catalog.data.defaultProvider && <span className="text-xs text-primary">Default</span>}
                    </button>
                  );
                })}
              </div>
            </>
          ) : (
            <ProviderForm key={provider.provider} provider={provider} active={catalog.data.defaultProvider === selected}
              step={step} go={setStep} changeProvider={() => pick(null)} refreshing={catalog.isFetching}
              refresh={async () => { await catalog.refetch(); }} />
          ))}
        </section>
      </div>
    </main>
  );
}

interface FormProps {
  provider: Provider;
  active: boolean;
  step: Step;
  go: (step: Step) => void;
  changeProvider: () => void;
  refreshing: boolean;
  refresh: () => Promise<void>;
}

function ProviderForm({ provider, active, step, go, changeProvider, refresh, refreshing }: FormProps) {
  const [modeId, setModeId] = useState(provider.defaults.mode);
  const [pickedModel, setPickedModel] = useState<string>();
  const [pickedEffort, setPickedEffort] = useState<Effort>();
  const [makeDefault, setMakeDefault] = useState(false);
  const [token, setToken] = useState('');
  const [keySaved, setKeySaved] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const busy = saving || refreshing;
  const mode = provider.modes.find(m => m.mode === modeId);
  const available = mode?.availability.state === 'available';
  const ready = available && mode.models.length > 0;
  const needsKey = mode?.mode === 'api' && !mode.keyless && mode.availability.state !== 'disabled';
  const defaults = provider.defaults.mode === modeId ? provider.defaults : undefined;
  const model = mode?.models.find(m => m.id === (pickedModel ?? defaults?.model ?? mode.defaultModel));
  const efforts = model?.efforts ?? [];
  const effort = efforts.find(e => e === (pickedEffort ?? (defaults?.model === model?.id ? defaults?.effort : ''))) ?? '';
  const base = '/api/captain/ai/providers/' + encodeURIComponent(provider.provider);
  const name = familyLabel(provider.family);

  function changeMode(next: string) {
    const selected = provider.modes.find(m => m.mode === next);
    if (!selected) throw new Error('Unknown runtime mode');
    setModeId(selected.mode);
    setPickedModel(undefined);
    setPickedEffort(undefined);
    setToken('');
    setKeySaved(false);
    setError('');
  }

  async function save(action: 'key' | 'defaults') {
    setSaving(true);
    setError('');
    try {
      if (action === 'key') {
        const result = await mutationJSON<{ valid: boolean; saved: boolean }>({
          url: base + '/token', method: 'PUT', body: { token: token.trim() }, context: 'Save API key',
        });
        if (!result.valid || !result.saved) throw new Error('The API key was not saved.');
        setToken('');
        setKeySaved(true);
        await refresh();
      } else {
        if (!model || !ready) throw new Error('Choose an available runtime and model.');
        const body: Defaults & { makeDefault: boolean } = { mode: modeId, model: model.id, effort, makeDefault };
        await mutationJSON({ url: base + '/defaults', method: 'PUT', body, context: 'Save provider defaults' });
        go('Saved');
      }
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally {
      setSaving(false);
    }
  }

  if (step === 'Saved') return (
    <>
      <h2 className="text-lg font-semibold" role="status">Provider saved</h2>
      <p>{name} now uses {modeLabel[modeId]} with {model?.id}. You can close this tab and refresh providers in the original editor.</p>
      <Button variant="outline" onClick={() => { changeProvider(); void refresh(); }}>Set up another provider</Button>
    </>
  );

  return (
    <>
      <h2 className="text-lg font-semibold">{name} · {step}</h2>
      {step === 'Access' && (
        <>
          <div className="space-y-1">
            <label htmlFor="runtime-mode" className="font-medium">Runtime mode</label>
            <Select id="runtime-mode" required value={mode?.mode ?? ''} disabled={busy} onChange={e => changeMode(e.currentTarget.value)}>
              {!mode && <option value="" disabled>Choose a mode</option>}
              {provider.modes.map(m => (
                <option key={m.mode} value={m.mode} disabled={m.availability.state === 'disabled'}>
                  {modeLabel[m.mode]}{m.availability.state === 'disabled' ? ' (disabled)' : ''}
                </option>
              ))}
            </Select>
          </div>
          {mode && (
            <div className="flex items-center justify-between gap-3 rounded-md bg-muted/50 p-3">
              <div>
                {available && !ready
                  ? <p role="alert">No enabled models were reported. Check access and refresh.</p>
                  : <p className="font-medium">{ready ? 'Ready' : mode.availability.reason || mode.availability.state.replaceAll('_', ' ')}</p>}
                {mode.mode === 'api' && mode.keyless && <p>No API key required. This runtime runs locally.</p>}
                {mode.mode !== 'api' && <p>{available ? 'Uses your local sign-in.' : mode.availability.remediation}</p>}
              </div>
              <Button variant="ghost" size="sm" disabled={busy} onClick={refresh}>
                <UiRefresh className={refreshing ? 'animate-spin' : ''} /> Refresh
              </Button>
            </div>
          )}
          {needsKey && (
            <div className="space-y-2">
              <label className="font-medium" htmlFor="provider-key">API key</label>
              <input id="provider-key" type="password" autoComplete="new-password" spellCheck={false}
                className="block h-control-h w-full rounded-md border border-input bg-background px-3"
                required={!available} value={token} disabled={busy}
                onChange={e => { setToken(e.currentTarget.value); setError(''); setKeySaved(false); }} />
              <p className="text-xs text-muted-foreground">
                {available && 'Leave blank to keep the current key. '}Validation checks the provider’s model list and saves the key in the local Captain vault immediately. Changing defaults is a separate step.
              </p>
              <Button variant="outline" disabled={!token.trim() || busy} onClick={() => save('key')}>Validate and save key</Button>
              {keySaved && <p role="status">Key saved.</p>}
            </div>
          )}
        </>
      )}
      {step === 'Defaults' && (
        <>
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="space-y-1">
              <label htmlFor="model" className="font-medium">Model</label>
              <Select id="model" required value={model?.id ?? ''} onChange={e => { setPickedModel(e.currentTarget.value); setPickedEffort(undefined); }}>
                <option value="" disabled>Choose a model</option>
                {mode?.models.map(m => <option key={m.id} value={m.id}>{m.id}</option>)}
              </Select>
            </div>
            {efforts.length > 0 && (
              <div className="space-y-1">
                <label htmlFor="effort" className="font-medium">Reasoning effort</label>
                <Select id="effort" value={effort} onChange={e => setPickedEffort(efforts.find(v => v === e.currentTarget.value) ?? '')}>
                  <option value="">Model default</option>
                  {efforts.map(v => <option key={v} value={v}>{v}</option>)}
                </Select>
              </div>
            )}
          </div>
          {active ? <p>{name} is the current default provider.</p> : (
            <label className="flex items-center gap-2">
              <input type="checkbox" checked={makeDefault} onChange={e => setMakeDefault(e.currentTarget.checked)} />
              Make {name} the default for local runs without an explicit provider
            </label>
          )}
        </>
      )}
      {step === 'Review' && (
        <>
          <dl className="grid grid-cols-[auto_1fr] gap-x-5 gap-y-3 rounded-lg bg-muted/50 p-4">
            <dt>Provider</dt><dd>{name}</dd>
            <dt>Runtime mode</dt><dd>{modeLabel[modeId]}</dd>
            <dt>Model</dt><dd className="break-all font-mono">{model?.id}</dd>
            {efforts.length > 0 && <><dt>Reasoning effort</dt><dd>{effort || 'Model default'}</dd></>}
            <dt>Default provider</dt><dd>{makeDefault ? 'Change to ' + name : 'Unchanged'}</dd>
          </dl>
          <p className="text-muted-foreground">Saves these defaults to your local Captain configuration. Project files stay unchanged.</p>
        </>
      )}
      {error && <p role="alert" className="text-destructive">{error}</p>}
      <footer className="flex items-center justify-between gap-3 border-t border-border pt-4">
        <Button variant="ghost" disabled={busy} onClick={() => {
          setError('');
          if (step === 'Access') changeProvider();
          else go(step === 'Review' ? 'Defaults' : 'Access');
        }}>Back</Button>
        {step === 'Access' && <Button disabled={busy || !ready || !!token.trim()} onClick={() => go('Defaults')}>Continue</Button>}
        {step === 'Defaults' && <Button disabled={!model || !ready} onClick={() => go('Review')}>Review</Button>}
        {step === 'Review' && <Button disabled={busy || !model || !ready} onClick={() => save('defaults')}>{saving ? 'Saving…' : 'Save provider'}</Button>}
      </footer>
    </>
  );
}
