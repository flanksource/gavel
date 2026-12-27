import { useState } from 'react';
import { Button, SegmentedControl, Switch, type FieldTypeProps } from '@flanksource/clicky-ui/components';
import { UiAdd, UiChevronDown, UiChevronRight, UiTrash } from '@flanksource/clicky-ui/icons';
import { QUESTION_TYPES, changeQuestionType, questionOptions, questionType, readQuestions, withOptions, writeQuestions, type Question } from '../fixtureQuestions';
import { INPUT, useRows } from './FixtureEnv';
import { JsonText } from './FixtureJson';

const NOTE = 'text-xs text-muted-foreground';
const isObject = (value: unknown) => (value !== null && typeof value === 'object' && !Array.isArray(value) ? undefined : 'a schema is a JSON object');
const VIEWS = [{ id: 'questions', label: 'Questions' }, { id: 'json', label: 'JSON Schema' }] as const;

/** Edits the schema of a form's answer as the questions it asks, or as JSON for what those cannot say. */
export function QuestionsField({ field, value, onChange, fieldId, readOnly }: FieldTypeProps) {
  const [view, setView] = useState<'questions' | 'json'>('questions');
  const [questions, setQuestions] = useRows<Question, unknown>({ value, read: readQuestions, write: next => writeQuestions(next, value), onChange });
  const [open, setOpen] = useState(-1);
  return (
    <div role="group" aria-label={field.label} className="flex min-w-0 flex-col gap-2">
      <div><SegmentedControl aria-label="Edit the form as" size="sm" value={view} options={VIEWS.map(option => ({ ...option }))} onChange={setView} /></div>
      {view === 'json' ? <JsonText id={fieldId} label={field.label} value={value ?? { type: 'object', properties: {} }} readOnly={readOnly} check={isObject} onChange={onChange} /> : (
        <>
          {questions.length > 0 && (
            <ul className="divide-y divide-border rounded-md border border-border">
              {questions.map((question, i) => (
                <QuestionRow key={i} question={question} open={open === i} repeated={questions.findIndex(other => other.name === question.name) !== i} readOnly={readOnly}
                  onOpen={() => setOpen(open === i ? -1 : i)} onChange={next => setQuestions(questions.map((other, at) => (at === i ? next : other)))} onJson={() => setView('json')}
                  onRemove={() => { setOpen(-1); setQuestions(questions.filter((_, at) => at !== i)); }} />
              ))}
            </ul>
          )}
          {!readOnly && <div><Button type="button" size="sm" variant="outline" onClick={() => { setOpen(questions.length); setQuestions([...questions, { name: '', required: true, schema: { type: 'string' } }]); }}><UiAdd className="mr-1" />Add question</Button></div>}
        </>
      )}
    </div>
  );
}

interface RowProps { question: Question; open: boolean; repeated: boolean; readOnly: boolean; onOpen: () => void; onChange: (question: Question) => void; onJson: () => void; onRemove: () => void }

function QuestionRow({ question, open, repeated, readOnly, onOpen, onChange, onJson, onRemove }: RowProps) {
  const { name, schema, required } = question;
  const type = questionType(schema);
  const options = questionOptions(schema);
  const set = (key: string, text: string) => { const { [key]: _old, ...rest } = schema; onChange({ ...question, schema: text ? { ...rest, [key]: text } : rest }); };
  return (
    <li className="flex min-w-0 flex-col gap-3 px-3 py-2">
      <div className="flex min-w-0 items-center gap-2">
        <button type="button" className="flex min-w-0 flex-1 items-center gap-2 text-left text-sm" aria-expanded={open} onClick={onOpen}>
          {open ? <UiChevronDown /> : <UiChevronRight />}<span className="truncate font-medium">{String(schema.title ?? (name || 'New question'))}</span>
          <span className={NOTE}>{QUESTION_TYPES.find(item => item.id === type)?.label ?? 'Custom'}{required ? '' : ', optional'}</span>
        </button>
        {!readOnly && <Button type="button" size="sm" variant="ghost" aria-label={`Remove question ${name}`} title="Remove" onClick={onRemove}><UiTrash /></Button>}
      </div>
      {open && (
        <div className="flex min-w-0 flex-col gap-3 pl-6">
          <Line label="Question"><input aria-label="Question" className={`${INPUT} font-sans`} value={String(schema.title ?? '')} placeholder={name || 'Is it ready to ship?'} disabled={readOnly} onChange={event => set('title', event.target.value)} /></Line>
          <Line label="Answer name" note={repeated ? `${name} is already used.` : 'Later steps read the answer by this name.'} bad={repeated}>
            <input aria-label="Answer name" className={`${INPUT} max-w-72`} value={name} placeholder="approved" spellCheck={false} disabled={readOnly} onChange={event => onChange({ ...question, name: event.target.value.trim() })} />
          </Line>
          <Line label="Answer">
            {type ? (
              <select aria-label="Answer type" className={`${INPUT} max-w-72 font-sans`} value={type} disabled={readOnly} onChange={event => onChange({ ...question, schema: changeQuestionType(schema, event.target.value) })}>
                {QUESTION_TYPES.map(item => <option key={item.id} value={item.id}>{item.label}</option>)}
              </select>
            ) : <span className={NOTE}>This answer uses settings the list cannot show. <button type="button" className="text-primary hover:underline" onClick={onJson}>Edit it as JSON Schema</button></span>}
          </Line>
          {options && <Options options={options} readOnly={readOnly} onChange={next => onChange({ ...question, schema: withOptions(schema, next) })} />}
          <Line label="Help"><input aria-label="Help" className={`${INPUT} font-sans`} value={String(schema.description ?? '')} placeholder="Optional, shown with the question" disabled={readOnly} onChange={event => set('description', event.target.value)} /></Line>
          <label className="flex items-center gap-2 text-sm"><Switch aria-label="Required" checked={required} disabled={readOnly} onChange={next => onChange({ ...question, required: next })} />Required</label>
        </div>
      )}
    </li>
  );
}

function Options({ options, onChange, readOnly }: { options: string[]; onChange: (options: string[]) => void; readOnly: boolean }) {
  const [rows, setRows] = useRows<string, string[]>({ value: options, read: held => (held.length > 0 ? held : ['']), write: next => [...new Set(next.filter(Boolean))], onChange });
  return (
    <Line label="Options" note="One per line.">
      <textarea aria-label="Options" className={`${INPUT} h-auto py-2 font-sans`} rows={Math.max(3, rows.length + 1)} value={rows.join('\n')} disabled={readOnly} onChange={event => setRows(event.target.value.split('\n'))} />
    </Line>
  );
}

function Line({ label, note, bad, children }: { label: string; note?: string; bad?: boolean; children: React.ReactNode }) {
  return <div className="flex min-w-0 flex-col gap-1"><span className="text-sm">{label}</span>{children}{note && <span className={bad ? 'text-xs text-destructive' : NOTE}>{note}</span>}</div>;
}
