import { useState } from 'react';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { afterEach, expect, it, vi } from 'vitest';
import { RemoteRules, type RemoteRule } from './RemoteRules';

afterEach(() => vi.unstubAllGlobals());

const catalog = {
  schema: { type: 'object' as const, properties: {} }, defaults: {},
  frameworks: ['go test', 'vitest'], aliases: { go: 'go test', vitest: 'vitest' }, linters: ['eslint'], os: 'linux',
};

function mount(rule: RemoteRule) {
  const fetchMock = vi.fn();
  vi.stubGlobal('fetch', fetchMock);
  function Rules() {
    const [rules, setRules] = useState([rule]);
    return <>
      <RemoteRules catalog={catalog} rules={rules} runners={['local', 'team']} onChange={setRules} />
      <output data-testid="value">{JSON.stringify(rules)}</output>
    </>;
  }
  render(<QueryClientProvider client={new QueryClient()}><Rules /></QueryClientProvider>);
  fireEvent.click(screen.getByRole('button', { name: new RegExp(rule.runner) }));
  return fetchMock;
}

const saved = () => JSON.parse(screen.getByTestId('value').textContent!);

it('repairs a rule for a missing runner and selects frameworks without respelling the ones it has', () => {
  mount({ runner: 'gone', frameworks: ['go'], linters: ['custom'], paths: ['src/**'] });
  const picker = screen.getByLabelText('Runner');
  expect(within(picker).getByRole('option', { name: 'gone (missing)' })).toBeTruthy();
  fireEvent.change(picker, { target: { value: 'team' } });
  fireEvent.click(screen.getByRole('button', { name: 'Frameworks' }));
  expect(screen.queryByText('go test')).toBeNull();
  fireEvent.click(screen.getByText('vitest'));
  expect(saved()).toEqual([{ runner: 'team', frameworks: ['go', 'vitest'], linters: ['custom'], paths: ['src/**'] }]);
});

it('tries a condition on the framework names of a real run and saves only the expression', async () => {
  const fetchMock = mount({ runner: 'team', frameworks: ['go'] });
  fireEvent.click(screen.getByRole('button', { name: 'Try it' }));
  const dialog = within(screen.getByRole('dialog'));
  fireEvent.change(dialog.getByLabelText('Expression'), { target: { value: 'ci' } });
  fireEvent.click(dialog.getByLabelText('CI'));
  fetchMock.mockResolvedValueOnce(Response.json({ matches: true }));
  fireEvent.click(dialog.getByRole('button', { name: 'Evaluate' }));
  expect((await dialog.findByRole('status')).textContent).toBe('The condition matches');
  expect(fetchMock.mock.calls[0][0]).toBe('/api/settings/remote/when');
  expect(JSON.parse(fetchMock.mock.calls[0][1].body)).toEqual({ when: 'ci', os: 'linux', ci: true, frameworks: ['go test'], linters: [], changed: [], env: {} });
  expect(saved()[0].when).toBeUndefined();
  fireEvent.click(dialog.getByRole('button', { name: 'Use expression' }));
  expect(saved()).toEqual([{ runner: 'team', frameworks: ['go'], when: 'ci' }]);
});
