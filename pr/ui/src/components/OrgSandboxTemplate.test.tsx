// Tests the organization's sandbox template card: the substrate template its runs are created from,
// what it runs and what runs may reach, which every member sees read-only.
import { act, render, screen } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { queryTestWrapper } from './todos/queryTestWrapper';
import { OrgSandboxTemplatePanel, type SandboxTemplate } from './OrgSandboxTemplate';

const template: SandboxTemplate = {
  name: 'gavel-beta-0123-abcd',
  size: { cpuMillicores: 2000, memoryBytes: 4 * 2 ** 30 },
  base: 'gavel-runner',
  image: 'ghcr.io/flanksource/gavel-runner@sha256:1234',
  egress: ['proxy.golang.org', 'github.com'],
};

// stubServer answers /api/sandbox-template with answer, or 404 without one.
function stubServer(answer?: SandboxTemplate) {
  vi.stubGlobal('fetch', vi.fn(async (input: RequestInfo | URL) => {
    if (String(input) !== '/api/sandbox-template') throw new Error(`unexpected fetch ${String(input)}`);
    if (!answer) return new Response(JSON.stringify({ error: 'serve runs without --sandbox substrate' }), { status: 404 });
    return new Response(JSON.stringify(answer));
  }));
}

afterEach(() => {
  vi.unstubAllGlobals();
});

it('shows the template runs are created from, what it runs and what runs reach', async () => {
  stubServer(template);
  render(<OrgSandboxTemplatePanel />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('gavel-beta-0123-abcd')).toBeTruthy();
  expect(screen.getByText('Not made yet: the next run or sticky sandbox makes it.')).toBeTruthy();
  expect(screen.getByText('A copy of gavel-runner at 2 CPU · 4 GiB')).toBeTruthy();
  expect(screen.getByText('ghcr.io/flanksource/gavel-runner@sha256:1234')).toBeTruthy();
  expect(screen.getByText(/No golden snapshot: each new environment boots from the image/)).toBeTruthy();
  expect(screen.getByRole('list', { name: 'Hosts runs can reach' }).textContent).toBe('proxy.golang.orggithub.com');
  expect(screen.getByText(/besides the APIs of the organization's model keys/)).toBeTruthy();
});

it('shows the made template\'s UID, and the base\'s image when serve sets none', async () => {
  stubServer({ ...template, uid: '6f1c', image: undefined });
  render(<OrgSandboxTemplatePanel />, { wrapper: queryTestWrapper() });

  expect(await screen.findByText('UID 6f1c')).toBeTruthy();
  expect(screen.getByText('the base template\'s image')).toBeTruthy();
});

it('shows nothing on a dashboard without substrate', async () => {
  stubServer();
  const { container } = render(<OrgSandboxTemplatePanel />, { wrapper: queryTestWrapper() });

  await act(() => new Promise(resolve => setTimeout(resolve, 50)));
  expect(vi.mocked(fetch)).toHaveBeenCalled();
  expect(container.textContent, 'not even its heading').toBe('');
});
