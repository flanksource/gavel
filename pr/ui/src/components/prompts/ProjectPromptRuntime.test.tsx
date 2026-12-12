import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ProjectPromptRunDialog } from './ProjectPromptRunDialog';

vi.mock('../../eventHub', () => ({ openEventStream: () => ({
  addEventListener: vi.fn(), removeEventListener: vi.fn(), close: vi.fn(),
}) }));

const launch = { project: 'acme', workDir: '/work/acme', path: 'src/app.ts' };
const prompt = 'review-file';
const runURL = `/api/v1/prompt/run?args=${prompt}`;

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

async function selectPrompt() {
  const fetchMock = vi.fn(async (url: string, _init?: RequestInit) => {
    if (url === `/api/settings/prompts/catalog?project=${launch.project}`) {
      return Response.json([{ id: `library.${prompt}`, variables: ['file'], effective: { mode: 'api', model: 'inherited-model' } }]);
    }
    if (url === '/api/chat/models') {
      return Response.json([{
        id: 'example-api', provider: 'example', label: 'Example model', reasoning: true,
        capabilitiesKnown: true, supportedEfforts: ['low', 'high'], configured: true,
        runtime: { model: 'example-model', mode: 'api' },
      }]);
    }
    if (url === '/api/chat/runtimes') {
      return Response.json([{
        family: 'example', provider: 'example', catalogPrefix: 'example',
        modes: [{ mode: 'api', schema: { type: 'object', properties: { model: { type: 'string' }, effort: { type: 'string' } } } }],
      }]);
    }
    if (url === runURL) return Response.json({ runId: 'review-run' });
    throw new Error(`Unexpected request: ${url}`);
  });
  vi.stubGlobal('fetch', fetchMock);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={client}><ProjectPromptRunDialog {...launch} onClose={vi.fn()} /></QueryClientProvider>);
  fireEvent.click(await screen.findByRole('button', { name: 'Toggle options' }));
  fireEvent.mouseDown(await screen.findByRole('option', { name: prompt }));
  return fetchMock;
}

describe('ProjectPromptRunDialog runtime', () => {
  it.each([
    { settings: 'inherited runtime', override: false, spec: {} },
    { settings: 'selected model and effort', override: true, spec: { model: 'example-model', mode: 'api', effort: 'high' } },
  ])('runs in the selected checkout with $settings', async ({ override, spec }) => {
    const fetchMock = await selectPrompt();
    const bar = within(await screen.findByRole('group', { name: 'Prompt runtime' }));
    const model = bar.getByTitle('Model — unspecified');
    if (override) {
      fireEvent.click(model);
      fireEvent.mouseDown(await screen.findByRole('option', { name: 'Example model' }));
      fireEvent.click(bar.getByTitle('Runtime options'));
      fireEvent.click(await screen.findByRole('menuitem', { name: 'Effort' }));
      fireEvent.click(await screen.findByRole('menuitem', { name: 'High' }));
    }
    fireEvent.click(screen.getByRole('button', { name: 'Run prompt' }));
    await waitFor(() => {
      const request = fetchMock.mock.calls.find(([url]) => url === runURL)?.[1];
      expect(request?.method).toBe('POST');
      expect(JSON.parse(String(request?.body))).toEqual({
        variables: { file: launch.path }, spec: { ...spec, setup: { cwd: launch.workDir } },
      });
    });
  });
});
