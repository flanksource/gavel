// One runtime preset: its name, scope and description, and its run settings by tab. Whoever may
// change it edits them; anyone else, and everyone on a built-in preset, reads them.
import { useEffect, useId, useMemo, useRef, useState, type ReactNode } from 'react';
import {
  PermissionStrategiesEditor,
  projectRuntimePresetSpec,
  ResolutionPreview,
  RUNTIME_PROFILE_SCOPES,
  SPEC_RUNTIME_TABS,
  SpecRuntimeBar,
  SpecRuntimeEditor,
  ToolSchemaBrowser,
  useRuntimePresetResolution,
  withUserRule,
  type PermissionPolicy,
  type PermissionRule,
  type RuntimeProfileScope,
  type SpecRuntimeFamily,
  type SpecRuntimeTab,
  type ToolMeta,
  type ToolPolicy,
} from '@flanksource/clicky-ui/ai';
import { Button, Field, InputField, Modal, Select } from '@flanksource/clicky-ui/components';
import { Badge } from '@flanksource/clicky-ui/data';
import { UiArrowLeft, UiCopy, UiTrash } from '@flanksource/clicky-ui/icons';
import { runtimePresetClient, type StoredRuntimePreset } from './runtimePresetCatalog';

interface Props {
  scopeQuery: string;
  preset: StoredRuntimePreset;
  // presets are the library's, which the preview resolves the preset among.
  presets: StoredRuntimePreset[];
  nameFree: boolean;
  families: SpecRuntimeFamily[];
  tools: ToolMeta[];
  // canEdit is whether the caller may change the library; a read-only source's presets still can't be.
  canEdit: boolean;
  // usedBy names the profiles holding the preset, which keep it from being deleted.
  usedBy: string[];
  duplicating: boolean;
  deleting: boolean;
  onBack: () => void;
  onChange: (preset: StoredRuntimePreset) => void;
  onDuplicate: () => void;
  onDelete: () => void;
  tokens?: ReactNode;
}

export function RuntimePresetDetail({ scopeQuery, preset, presets, nameFree, families, tools, canEdit, usedBy, duplicating, deleting, onBack, onChange, onDuplicate, onDelete, tokens }: Props) {
  const id = useId();
  const top = useRef<HTMLDivElement>(null);
  const [confirming, setConfirming] = useState(false);
  const client = useMemo(() => runtimePresetClient(scopeQuery, tools), [scopeQuery, tools]);
  const resolution = useRuntimePresetResolution(client, preset, presets);
  const writable = canEdit && preset.source.writable;
  const changeSpec = (spec: StoredRuntimePreset['spec']) => onChange({ ...preset, spec: projectRuntimePresetSpec(spec) });
  const changeRules = (toolPolicy: PermissionPolicy) => changeSpec({ ...preset.spec, toolPolicy });

  // The list may have been scrolled down to the preset's row.
  useEffect(() => {
    top.current?.scrollIntoView?.({ block: 'nearest' });
  }, []);

  const tabs: SpecRuntimeTab[] = [
    ...['model', 'system', 'permissions', 'environment', 'workflow'].flatMap(tab => SPEC_RUNTIME_TABS.filter(item => item.id === tab)).map(tab => ({
      id: tab.id, label: tab.id === 'system' ? 'Prompt' : tab.label, sections: tab.sections,
    })),
    {
      id: 'tools',
      label: 'Tool rules',
      content: (
        <ToolRules
          rules={preset.spec.toolPolicy ?? []}
          tools={resolution.result?.tools ?? tools}
          effective={resolution.result?.permissions}
          writable={writable}
          onChange={changeRules}
        />
      ),
    },
    ...(tokens ? [{ id: 'tokens', label: 'LLM tokens', content: tokens }] : []),
    { id: 'preview', label: 'Preview', content: <div className="[&>div]:p-0"><ResolutionPreview state={resolution} /></div> },
  ];

  return (
    <div ref={top} className="flex scroll-mt-8 flex-col gap-5">
      <Button variant="ghost" size="sm" className="-ml-2 self-start text-muted-foreground" onClick={onBack}>
        <UiArrowLeft /> Runtime presets
      </Button>
      <header className="flex flex-wrap items-start justify-between gap-4">
        <div className="flex min-w-0 flex-[1_1_20rem] flex-col gap-1.5">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="text-xl! font-semibold tracking-tight [overflow-wrap:anywhere]">{preset.name || 'Unnamed preset'}</h2>
            {!preset.source.writable && <Badge tone="neutral">{preset.source.kind === 'builtin' ? 'Built-in' : 'Read-only'}</Badge>}
            {!writable && <Badge tone="neutral">{`${preset.scope} scope`}</Badge>}
          </div>
          {!writable && preset.description && <p className="text-muted-foreground">{preset.description}</p>}
          {canEdit && !preset.source.writable && <p className="text-muted-foreground">It can't be changed. Duplicate it to make your own version.</p>}
          {!canEdit && <p className="text-muted-foreground">Only an organization admin changes these presets.</p>}
        </div>
        {canEdit && (
          <div className="flex gap-2">
            <Button variant="outline" loading={duplicating} onClick={onDuplicate}><UiCopy /> Duplicate</Button>
            {writable && (
              <Button
                variant="ghost"
                className="text-destructive"
                disabled={usedBy.length > 0}
                title={usedBy.length > 0 ? `Used by ${usedBy.join(', ')}` : undefined}
                onClick={() => setConfirming(true)}
              >
                <UiTrash /> Delete
              </Button>
            )}
          </div>
        )}
      </header>
      {writable && (
        <div className="grid gap-4 sm:grid-cols-[minmax(0,1fr)_12rem]">
          <Field label="Name" htmlFor={`${id}-name`} error={nameFree ? undefined : 'Give it a name no other preset has.'}>
            <InputField id={`${id}-name`} value={preset.name} invalid={!nameFree} onChange={name => onChange({ ...preset, name })} />
          </Field>
          <Field label="Scope" htmlFor={`${id}-scope`}>
            <Select
              id={`${id}-scope`}
              value={preset.scope}
              onChange={event => onChange({ ...preset, scope: event.target.value as RuntimeProfileScope })}
              options={RUNTIME_PROFILE_SCOPES.map(scope => ({ value: scope, label: scope.charAt(0).toUpperCase() + scope.slice(1) }))}
            />
          </Field>
          <Field label="Description" htmlFor={`${id}-description`} className="sm:col-span-2">
            <InputField as="textarea" rows={2} id={`${id}-description`} value={preset.description ?? ''} placeholder="When to pick this preset" onChange={description => onChange({ ...preset, description })} />
          </Field>
        </div>
      )}
      <SpecRuntimeEditor
        value={preset.spec}
        onChange={changeSpec}
        families={families}
        variant="preset"
        showHeader={false}
        readOnly={!writable}
        tabs={tabs}
        beforeSections={<SpecRuntimeBar className="mb-2" value={preset.spec} onChange={changeSpec} families={families} variant="preset" readOnly={!writable} />}
      />
      {confirming && (
        <Modal
          open
          size="sm"
          title={`Delete ${preset.name}?`}
          onClose={() => setConfirming(false)}
          footer={(
            <div className="flex items-center justify-end gap-2">
              <Button variant="outline" onClick={() => setConfirming(false)}>Cancel</Button>
              <Button variant="destructive" loading={deleting} onClick={() => { setConfirming(false); onDelete(); }}>Delete preset</Button>
            </div>
          )}
        >
          <p className="text-sm">New runs can't pick it any more.</p>
        </Modal>
      )}
    </div>
  );
}

// ToolRules are the preset's ordered tool rules, and under them each tool with what they make of it.
function ToolRules({ rules, tools, effective, writable, onChange }: {
  rules: PermissionPolicy;
  tools: ToolMeta[];
  effective?: Record<string, ToolPolicy>;
  writable: boolean;
  onChange: (rules: PermissionPolicy) => void;
}) {
  return (
    <div className="flex flex-col gap-4">
      <fieldset disabled={!writable} className="m-0 min-w-0 border-0 p-0">
        <PermissionStrategiesEditor value={rules} tools={tools} onChange={writable ? onChange : () => undefined} />
      </fieldset>
      {tools.length > 0 && (
        <section className="flex flex-col gap-2">
          <h3>Tools</h3>
          <ToolSchemaBrowser
            tools={tools}
            value={effective ?? {}}
            {...(writable ? { onRule: (rule: PermissionRule) => onChange(withUserRule(rules, rule)) } : {})}
            className="h-[32rem]"
          />
        </section>
      )}
    </div>
  );
}
