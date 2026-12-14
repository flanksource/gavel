import { useState } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { RemoteRules, type RemoteRule } from './RemoteRules';

afterEach(() => vi.unstubAllGlobals());

function mount() {
  const fetchMock = vi.fn().mockResolvedValueOnce(Response.json({ frameworks: ['go test', 'vitest'], aliases: { go: 'go test' }, linters: ['eslint'], os: 'linux' }));
  vi.stubGlobal('fetch', fetchMock);
  function Rules() {
    const [rules, setRules] = useState<RemoteRule[]>([{ runner: 'gone', frameworks: ['go'], linters: ['-eslint'], paths: ['src/**'] }]);
    return <>
      <RemoteRules rules={rules} runners={['local', 'team']} onChange={setRules} />
      <output data-testid="value">{JSON.stringify(rules)}</output>
    </>;
  }
  render(<QueryClientProvider client={new QueryClient()}><Rules /></QueryClientProvider>);
  fireEvent.click(screen.getByRole('button', { name: /gone/ }));
  return fetchMock;
}

it('exposes missing targets for repair and round-trips include and exclude selections without rewriting other fields', async () => {
  mount();
  const picker = screen.getByLabelText('Runner');
  expect(within(picker).getByRole('option', { name: /gone.*missing/i })).toBeTruthy();
  fireEvent.change(picker, { target: { value: 'team' } });
  fireEvent.click(await screen.findByRole('combobox', { name: /Frameworks/i }));
  expect(screen.queryByText('go test')).toBeNull();
  fireEvent.click(await screen.findByText('vitest'));
  fireEvent.click(screen.getByText('vitest'));
  expect(JSON.parse(screen.getByTestId('value').textContent!)).toEqual([
    { runner: 'team', frameworks: ['go', '-vitest'], linters: ['-eslint'], paths: ['src/**'] },
  ]);
});

it('previews edited CEL with explicit sample data and applies only the expression', async () => {
  const fetchMock = mount();
  fireEvent.click(await screen.findByRole('button', { name: 'CEL playground' }));
  const dialog = within(screen.getByRole('dialog'));
  fireEvent.change(dialog.getByLabelText('Expression'), { target: { value: 'ci' } });
  fireEvent.click(dialog.getByLabelText('CI'));
  fetchMock.mockResolvedValueOnce(Response.json({ matches: true }));
  fireEvent.click(dialog.getByRole('button', { name: 'Evaluate' }));
  expect(await dialog.findByText('Condition matched')).toBeTruthy();
  expect(fetchMock.mock.calls[1][0]).toBe('/api/settings/remote/when');
  expect(JSON.parse(fetchMock.mock.calls[1][1].body)).toMatchObject({ ci: true, when: 'ci', env: {} });
  expect(screen.getByTestId('value').textContent).not.toContain('"when"');
  fireEvent.click(dialog.getByRole('button', { name: 'Use expression' }));
  expect(JSON.parse(screen.getByTestId('value').textContent!)[0].when).toBe('ci');
});
