import { Switch, defineFormExtension, type FieldTypeProps, type FormExtension, type LookupFetcher } from '@flanksource/clicky-ui/components';
import {
  ACTION_FORMAT, CEL_FORMAT, COMMANDS_FORMAT, CONNECTIONS_FORMAT, CRITERIA_FORMAT, DATA_FORMAT, ENV_FORMAT, ENV_VARS_FORMAT, FLAG_FORMAT, ON_FORMAT, OPERATION_PARAMS_FORMAT, OPTIONAL_FORMAT, PICKER_FORMAT, PROMPT_FORMAT, PR_URL_FORMAT, QUESTIONS_FORMAT,
  RANGE_FORMAT, RECORDS_FORMAT, SECTION_FORMAT, SINCE_FORMAT, SERVICES_FORMAT, TEXT_MAP_FORMAT,
} from '../fixtureEditors';
import { CHOICE_FORMAT } from '../fixtureChoice';
import { SEGMENTS_FORMAT } from '../fixtureServices';
import { VALUE_FORMAT } from '../fixtureValue';
import { CelField } from './FixtureCel';
import { ChoiceField, SegmentsField } from './FixtureChoice';
import { ConnectionsField } from './FixtureConnections';
import { EnvField, EnvVarsField, TextMapField } from './FixtureEnv';
import { DataField } from './FixtureJson';
import { CommandsField, CriteriaField } from './FixtureList';
import { RangeField, SinceField } from './FixtureNumbers';
import { OperationParams, PickerField } from './FixturePicker';
import { PromptField } from './FixturePrompt';
import { ActionField, PullRequestUrlField } from './FixturePullRequest';
import { QuestionsField } from './FixtureQuestions';
import { RecordsField } from './FixtureRecords';
import { FlagField, OptionalField, SectionField } from './FixtureSection';
import { ServicesField } from './FixtureServices';
import { FixtureValue } from './FixtureValue';

// A switch that is on until the file turns it off; on, the file leaves it out.
function OnSwitch({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  return <Switch id={fieldId} checked={value !== false} disabled={readOnly} aria-label={field.label} onChange={on => onChange(on ? undefined : false)} />;
}

/** The editors behind the formats withFixtureEditors marks. */
export function fixtureExtension(lookupFetcher?: LookupFetcher) {
  const extension: FormExtension = defineFormExtension({
    name: 'gavel-fixture-fields',
    formats: {
      [VALUE_FORMAT]: (props: FieldTypeProps) => <FixtureValue {...props} />,
      [CHOICE_FORMAT]: (props: FieldTypeProps) => <ChoiceField {...props} lookupFetcher={lookupFetcher} />,
      [SEGMENTS_FORMAT]: (props: FieldTypeProps) => <SegmentsField {...props} />,
      [RANGE_FORMAT]: (props: FieldTypeProps) => <RangeField {...props} />,
      [SINCE_FORMAT]: (props: FieldTypeProps) => <SinceField {...props} />,
      [CEL_FORMAT]: (props: FieldTypeProps) => <CelField {...props} />,
      [ENV_FORMAT]: (props: FieldTypeProps) => <EnvField {...props} />,
      [TEXT_MAP_FORMAT]: (props: FieldTypeProps) => <TextMapField {...props} />,
      [ENV_VARS_FORMAT]: (props: FieldTypeProps) => <EnvVarsField {...props} />,
      [CONNECTIONS_FORMAT]: (props: FieldTypeProps) => <ConnectionsField {...props} {...(lookupFetcher ? { lookupFetcher } : {})} />,
      [PROMPT_FORMAT]: (props: FieldTypeProps) => <PromptField {...props} {...(lookupFetcher ? { lookupFetcher } : {})} />,
      [SECTION_FORMAT]: (props: FieldTypeProps) => <SectionField {...props} extensions={extensions} />,
      [SERVICES_FORMAT]: (props: FieldTypeProps) => <ServicesField {...props} extensions={extensions} />,
      [OPTIONAL_FORMAT]: (props: FieldTypeProps) => <OptionalField {...props} />,
      [CRITERIA_FORMAT]: (props: FieldTypeProps) => <CriteriaField {...props} />,
      [COMMANDS_FORMAT]: (props: FieldTypeProps) => <CommandsField {...props} />,
      [QUESTIONS_FORMAT]: (props: FieldTypeProps) => <QuestionsField {...props} />,
      [ACTION_FORMAT]: (props: FieldTypeProps) => <ActionField {...props} />,
      [PR_URL_FORMAT]: (props: FieldTypeProps) => <PullRequestUrlField {...props} />,
      [DATA_FORMAT]: (props: FieldTypeProps) => <DataField {...props} />,
      [PICKER_FORMAT]: (props: FieldTypeProps) => <PickerField {...props} />,
      [OPERATION_PARAMS_FORMAT]: (props: FieldTypeProps) => <OperationParams {...props} extensions={extensions} />,
      [FLAG_FORMAT]: (props: FieldTypeProps) => <FlagField {...props} />,
      [RECORDS_FORMAT]: (props: FieldTypeProps) => <RecordsField {...props} />,
      [ON_FORMAT]: (props: FieldTypeProps) => <OnSwitch {...props} />,
    },
  });
  const extensions = [extension];
  return extension;
}
