import { createContext, useContext, type ComponentType } from 'react';
import { Button } from '@flanksource/clicky-ui/components';
import { UiArrowLeft, UiChevronDown, UiChevronUp } from '@flanksource/clicky-ui/icons';
import type { DocumentSchemaFormProps } from '@flanksource/clicky-ui/monaco';
import { connectionLookupFetcher, connectionsBase } from '../prompts';
import { DocumentContext } from './fixtureContext';
import { FixtureForm, FixtureStepFields } from './FixtureForm';
import { RecentRunsProvider } from './StepResults';
import type { UseRecentRuns } from '../stepHistory';

export interface StepFocus {
  /** The step of the document's `steps:` the form shows on its own; -1 shows the whole file. */
  index: number;
  onChange: (index: number) => void;
}

export const StepFocusContext = createContext<StepFocus>({ index: -1, onChange: () => {} });

/** The document's form, or one step's when StepFocusContext names one the document has. Its steps show the runs useRecentRuns returns. */
export function fixtureForm(scope: { baseUrl?: string; runId?: string }, useRecentRuns?: UseRecentRuns): ComponentType<DocumentSchemaFormProps> {
  // The run server's connection catalog is behind the `format: connection` pickers.
  const lookups = { lookupFetcher: connectionLookupFetcher(scope), connectionApiBase: connectionsBase(scope) };
  return function EditorForm(props: DocumentSchemaFormProps) {
    const focus = useContext(StepFocusContext);
    const steps = Array.isArray(props.value.steps) ? (props.value.steps as unknown[]) : [];
    const step = steps[focus.index];
    if (step === null || typeof step !== 'object') return <FixtureForm {...props} {...lookups} useRecentRuns={useRecentRuns} />;
    return (
      <DocumentContext.Provider value={props.value}>
        <RecentRunsProvider useRecentRuns={useRecentRuns}>
        <section aria-label="Step">
          <FixtureStepFields
            key={focus.index}
            items={props.schema.properties?.steps?.items}
            defs={props.schema.$defs}
            step={step as Record<string, unknown>}
            onChange={next => props.onChange({ ...props.value, steps: steps.map((item, i) => (i === focus.index ? next : item)) })}
            layout={props.layout}
            lead={(
              <>
                <Button type="button" size="sm" variant="ghost" onClick={() => focus.onChange(-1)}><UiArrowLeft className="mr-1" />Whole file</Button>
                <span aria-hidden className="text-muted-foreground">/</span>
              </>
            )}
            trail={(
              <>
                <span className="flex-1" />
                <span className="mr-1 text-xs text-muted-foreground tabular-nums">Step {focus.index + 1} of {steps.length}</span>
                <Button type="button" size="sm" variant="outline" aria-label="Previous step" title="Previous step" disabled={focus.index === 0} onClick={() => focus.onChange(focus.index - 1)}>
                  <UiChevronUp />
                </Button>
                <Button type="button" size="sm" variant="outline" aria-label="Next step" title="Next step" disabled={focus.index === steps.length - 1} onClick={() => focus.onChange(focus.index + 1)}>
                  <UiChevronDown />
                </Button>
              </>
            )}
            {...lookups}
          />
        </section>
        </RecentRunsProvider>
      </DocumentContext.Provider>
    );
  };
}
