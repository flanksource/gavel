type Values = Record<string, unknown>;
export interface Question { name: string; required: boolean; schema: Values }

export const QUESTION_TYPES: { id: string; label: string; schema: Values }[] = [
  { id: 'text', label: 'Text', schema: { type: 'string' } },
  { id: 'choice', label: 'One of a list', schema: { type: 'string', enum: [] } },
  { id: 'choices', label: 'Several of a list', schema: { type: 'array', items: { type: 'string', enum: [] } } },
  { id: 'yes', label: 'Yes or no', schema: { type: 'boolean' } },
  { id: 'integer', label: 'Whole number', schema: { type: 'integer' } },
  { id: 'number', label: 'Number', schema: { type: 'number' } },
  { id: 'date', label: 'Date', schema: { type: 'string', format: 'date' } },
  { id: 'connection', label: 'Saved connection', schema: { type: 'string', format: 'connection' } },
];

const asValues = (value: unknown): Values => (value !== null && typeof value === 'object' && !Array.isArray(value) ? value as Values : {});
const isTextList = (value: unknown): value is string[] => Array.isArray(value) && value.every(item => typeof item === 'string');

/** The sort of question a property asks, or undefined for one only its JSON can show. */
export function questionType(schema: Values): string | undefined {
  if (schema.type === 'array') return isTextList(asValues(schema.items).enum) ? 'choices' : undefined;
  if (schema.type === 'string') {
    if (schema.enum !== undefined) return isTextList(schema.enum) ? 'choice' : undefined;
    if (schema.format === undefined) return 'text';
  }
  return QUESTION_TYPES.find(type => type.schema.enum === undefined && type.schema.type === schema.type && type.schema.format === schema.format)?.id;
}

/** The options a question offers, or undefined when it has none to offer. */
export function questionOptions(schema: Values): string[] | undefined {
  const held = schema.type === 'array' ? asValues(schema.items).enum : schema.enum;
  return isTextList(held) ? held : undefined;
}

export const withOptions = (schema: Values, options: string[]): Values => (schema.type === 'array' ? { ...schema, items: { ...asValues(schema.items), enum: options } } : { ...schema, enum: options });

/** The question asked another way: its wording stays, and its options where both have them. */
export function changeQuestionType(schema: Values, id: string): Values {
  const next = QUESTION_TYPES.find(type => type.id === id)!.schema;
  const { title, description } = schema;
  const kept = { ...(title === undefined ? {} : { title }), ...(description === undefined ? {} : { description }), ...next };
  const options = questionOptions(schema);
  return options && questionOptions(next) ? withOptions(kept, options) : kept;
}

/** Reads a form's schema as its questions. */
export function readQuestions(schema: unknown): Question[] {
  const { properties, required } = asValues(schema);
  return Object.entries(asValues(properties)).map(([name, property]) => ({ name, required: Array.isArray(required) && required.includes(name), schema: asValues(property) }));
}

/** Writes the questions into the schema they were read from, which keeps what else it says. */
export function writeQuestions(questions: readonly Question[], schema: unknown): Values {
  const { type: _type, properties: _properties, required: _required, ...rest } = asValues(schema);
  const named = questions.filter((question, i) => question.name !== '' && questions.findIndex(other => other.name === question.name) === i);
  const required = named.filter(question => question.required).map(question => question.name);
  return { type: 'object', ...rest, ...(required.length > 0 ? { required } : {}), properties: Object.fromEntries(named.map(question => [question.name, question.schema])) };
}
