import { cleanup, render, screen } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import TraceQuery from './TraceQuery';

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.history.replaceState(null, '', '/');
});

it('loads the selected trace window and links to sibling profiles under the remote run mount', async () => {
  const mount = '/api/project-runs/check/query/remote-builder';
  const profile = 'profile-traces-sql-audit';
  const filters = 'stream=worker%2Fone&afterSeq=3&toSeq=7';
  window.history.replaceState(null, '', `${mount}/${profile}?${filters}`);
  const spec = {
    openapi: '3.0.0',
    info: { title: 'Run traces', version: '1' },
    'x-clicky': { surfaces: [
      { key: 'profile-traces-terminal', entity: 'terminal', title: 'Terminal' },
      { key: profile, entity: 'sql_audit', title: 'SQL audit' },
    ] },
    paths: {
      [`/api/v1/profile/${profile}`]: {
        get: {
          operationId: 'list_audit', summary: 'SQL audit', responses: {},
          'x-clicky': { surface: profile, verb: 'list', scope: 'collection' },
          parameters: ['stream', 'afterSeq', 'toSeq'].map(name => ({ name, in: 'query', schema: { type: 'string' } })),
        },
      },
    },
  };
  vi.stubGlobal('fetch', async (path: string) => {
    if (path === `${mount}/api/openapi.json`) return Response.json(spec);
    if (path === `${mount}/api/v1/profile/${profile}`) return Response.json([]);
    if (path === `${mount}/api/v1/profile/${profile}?${filters}`) return Response.json([{ statement: 'select 42' }]);
    throw new Error(`Unexpected trace request ${path}`);
  });
  render(<TraceQuery mount={mount} />);
  expect(await screen.findByText('select 42')).toBeTruthy();
  expect(screen.getAllByRole('link', { name: 'Terminal' })[0].getAttribute('href')).toBe(`${mount}/profile-traces-terminal`);
});
