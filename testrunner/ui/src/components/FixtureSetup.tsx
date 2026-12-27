import type { ReactNode } from 'react';
import { JsonSchemaForm, SegmentedControl, type JsonSchemaObject, type JsonSchemaProperty } from '@flanksource/clicky-ui/components';
import {
  CHECKOUT_FIELDS, CHECKOUT_MODES, WORKTREE_FIELDS, WORKTREE_MODES, checkoutMode, withCheckoutMode, withKey, withWorktreeMode, worktreeMode,
} from '../fixtureSetup';
import type { FixtureFormProps } from './FixtureForm';

type Values = Record<string, unknown>;
type FormProps = Pick<FixtureFormProps, 'layout' | 'lookupFetcher' | 'connectionApiBase'>;

/** The git checkout and worktree a fixture runs in, showing only what the chosen mode reads. */
export function FixtureCheckout({ schema, value, onChange, ...form }: FormProps & {
  schema: JsonSchemaProperty;
  value: Values;
  onChange: (next: Values) => void;
}) {
  const checkout = asValues(value.checkout);
  const worktree = asValues(checkout.worktree);
  const checkoutSchema = schema.properties?.checkout;
  if (!checkoutSchema) return null;
  const mode = checkoutMode(checkout);
  const tree = worktreeMode(worktree);
  const setCheckout = (next: Values | undefined) => onChange(withKey(value, 'checkout', next));
  const setWorktree = (next: Values | undefined) => setCheckout(withKey({ ...checkout, mode }, 'worktree', next));
  return (
    <>
      <ModeSection title="Checkout" modes={CHECKOUT_MODES} mode={mode} onMode={next => setCheckout(withCheckoutMode(checkout, next))}>
        <ModeFields {...form} idPrefix="checkout" schema={checkoutSchema} fields={CHECKOUT_FIELDS[mode]} value={checkout} onChange={setCheckout} />
      </ModeSection>
      {mode !== 'none' && (
        <ModeSection title="Worktree" modes={WORKTREE_MODES} mode={tree} onMode={next => setWorktree(withWorktreeMode(worktree, next))}>
          <ModeFields {...form} idPrefix="worktree" schema={checkoutSchema.properties?.worktree} fields={WORKTREE_FIELDS[tree]} value={worktree} onChange={setWorktree} />
        </ModeSection>
      )}
    </>
  );
}

function ModeSection<Mode extends string>({ title, modes, mode, onMode, children }: {
  title: string;
  modes: { id: Mode; label: string; hint: string }[];
  mode: Mode;
  onMode: (mode: Mode) => void;
  children: ReactNode;
}) {
  return (
    <section aria-label={title} className="flex min-w-0 flex-col gap-2">
      <h3 className="text-sm font-medium">{title}</h3>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
        <SegmentedControl aria-label={title} size="sm" wrap value={mode} options={modes} onChange={onMode} />
        <span className="text-xs text-muted-foreground">{modes.find(item => item.id === mode)?.hint}</span>
      </div>
      {children}
    </section>
  );
}

function ModeFields({ schema, fields, value, onChange, layout, idPrefix, ...form }: FormProps & {
  schema: JsonSchemaProperty | undefined;
  fields: string[];
  value: Values;
  onChange: (next: Values) => void;
  idPrefix: string;
}) {
  const properties = Object.entries(schema?.properties ?? {});
  // A setting the mode does not read still shows when the file has it, so it can be removed.
  const shown = [...fields, ...Object.keys(value).filter(key => !fields.includes(key))].filter(key => key !== 'mode' && key !== 'worktree');
  if (!properties.some(([key]) => shown.includes(key))) return null;
  return (
    <JsonSchemaForm {...form} idPrefix={idPrefix} schema={{ ...schema, title: '', description: '', 'x-order': shown } as JsonSchemaObject} value={value} onChange={onChange}
      hiddenKeys={properties.map(([key]) => key).filter(key => !shown.includes(key))} layout={{ mode: 'inline', ...layout, help: 'hover' }} />
  );
}

const asValues = (value: unknown): Values => (value !== null && typeof value === 'object' && !Array.isArray(value) ? value as Values : {});
