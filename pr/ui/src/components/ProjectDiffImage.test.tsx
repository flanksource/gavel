import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, expect, it, vi } from 'vitest';
import { ProjectDiffView } from './ProjectDiffView';

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

it('previews the staged and working images separately in a linked worktree', async () => {
  const path = 'brand/icon 512.png';
  const patch = 'Binary files a/icon and b/icon differ';
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(Response.json({ path, binary: true, staged: patch, unstaged: patch })));
  render(<QueryClientProvider client={new QueryClient()}>
    <ProjectDiffView projectName="gtm" path={path} worktree="/linked" />
  </QueryClientProvider>);
  for (const [name, layer] of [['Unstaged changes', 'worktree'], ['Staged changes', 'index']] as const) {
    const section = await screen.findByRole('region', { name });
    const image = within(section).getByRole('img', { name: path });
    const url = new URL((image as HTMLImageElement).src);
    expect([url.pathname, Object.fromEntries(url.searchParams)]).toEqual(['/api/projects/gtm/diff', expect.objectContaining({ path, image: layer, worktree: '/linked' })]);
    fireEvent.click(image);
    expect(image.getAttribute('data-size')).toBe('actual');
  }
});
