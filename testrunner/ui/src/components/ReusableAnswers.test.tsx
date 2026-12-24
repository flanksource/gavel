import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import type { PromptSnapshot } from '@flanksource/clicky-ui/data';
import { answerLabels, withAnswers, type FormAnswers } from '../formHistory';
import { ReusableAnswers } from './ReusableAnswers';

const prompt: PromptSnapshot = {
  id: 'p1', title: 'purge', state: 'pending', labels: { file: '/work/purge.fixture.yaml', step: 'params' },
  value: { db: 'lab', dry: true },
  schema: {
    type: 'object',
    properties: { db: { type: 'string', title: 'Database' }, dry: { type: 'boolean' }, token: { type: 'string', format: 'password' } },
    allOf: [{ if: {}, then: { properties: { from: { type: 'string' } } } }],
  } as PromptSnapshot['schema'],
};
const answers = (runId: string, values: Record<string, unknown>): FormAnswers => ({ runId, started: '2026-12-01T08:00:00Z', values });
const serve = (status: number, body: unknown) => {
  const fetch = vi.fn(async (_url: string) => new Response(typeof body === 'string' ? body : JSON.stringify(body), { status }));
  vi.stubGlobal('fetch', fetch);
  return fetch;
};
const show = (over: Partial<PromptSnapshot> = {}) => render(
  <ReusableAnswers prompt={{ ...prompt, ...over }} basePath="/r9/api">{p => <input aria-label="value" defaultValue={JSON.stringify(p.value)} />}</ReusableAnswers>);
const value = () => JSON.parse((screen.getByLabelText('value') as HTMLInputElement).value) as unknown;

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe('ReusableAnswers', () => {
  it("refills the form with the picked run's values, and with its own when unpicked", async () => {
    const fetch = serve(200, [answers('run-2', { db: 'uat', dry: false }), answers('run-1', { db: 'qa' })]);
    show();

    const picker = await screen.findByLabelText('Reuse values from an earlier run');
    expect(fetch.mock.calls[0]?.[0]).toBe('/r9/api/form-history?file=%2Fwork%2Fpurge.fixture.yaml&step=params');
    expect(value()).toEqual({ db: 'lab', dry: true });
    fireEvent.change(picker, { target: { value: 'run-2' } });
    expect(value()).toEqual({ db: 'uat', dry: false });
    fireEvent.change(picker, { target: { value: '' } });
    expect(value()).toEqual({ db: 'lab', dry: true });
  });

  it('shows only the form when it was never answered, or is not a fixture form', async () => {
    const fetch = serve(200, []);
    show();
    await vi.waitFor(() => expect(fetch).toHaveBeenCalledTimes(1));
    expect(screen.queryByLabelText('Reuse values from an earlier run')).toBeNull();
    cleanup();

    show({ labels: { step: 'params' } });
    expect(fetch).toHaveBeenCalledTimes(1);
    expect(value()).toEqual({ db: 'lab', dry: true });
  });

  it('keeps the form answerable when the earlier values cannot be read', async () => {
    serve(500, 'corrupt snapshot');
    show();
    expect((await screen.findByRole('alert')).textContent).toContain('500 corrupt snapshot');
    expect(value()).toEqual({ db: 'lab', dry: true });
  });
});

describe('withAnswers', () => {
  it('drops a property the form no longer declares, and keeps one only a branch declares', () => {
    expect(withAnswers(prompt, answers('r', { db: 'uat', from: 'monday', removed: 1 })).value).toEqual({ db: 'uat', dry: true, from: 'monday' });
  });
});

describe('answerLabels', () => {
  it('names the sets by the values that differ, never a secret', () => {
    const labels = answerLabels(prompt, [answers('a', { db: 'uat', dry: true, token: 's3cret' }), answers('b', { db: 'qa', dry: true, token: 'other' })]);
    expect(labels.map(label => label.split(' · ').slice(1))).toEqual([['Database: uat'], ['Database: qa']]);
  });

  it('names a lone set by its values, leaving out empty ones', () => {
    expect(answerLabels(prompt, [answers('a', { db: 'uat', dry: false, from: '' })])[0]?.split(' · ').slice(1)).toEqual(['Database: uat', 'dry: false']);
  });
});
