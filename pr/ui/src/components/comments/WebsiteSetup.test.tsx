import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { WebsiteSetup } from './WebsiteSetup';

beforeEach(() => {
  vi.stubGlobal('matchMedia', () => ({ matches: true }));
  vi.stubGlobal('IntersectionObserver', class {
    observe() {}
    disconnect() {}
  });
  history.replaceState(null, '', '/review/#https://example.org/page?q=1#section');
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  history.replaceState(null, '', '/');
});

it('offers the draggable bookmark, retains the target and finishes without a practice step', () => {
  render(<WebsiteSetup />);
  fireEvent.click(screen.getByText('Set up bookmarklet'));
  fireEvent.click(screen.getByText('Next'));
  expect(location.search).toBe('?method=bookmarklet&step=2');
  const link = screen.getByRole('link', { name: 'Comment with Gavel' });
  expect(link.getAttribute('href')).toContain(location.origin + '/_assets/review/bookmarklet.js');
  expect(link.getAttribute('draggable')).toBe('true');
  expect(screen.getByRole('img').getAttribute('src')).toMatch(/Drag-still.webp$/);
  for (let i = 0; i < 3; i++) fireEvent.click(screen.getByText('Next'));
  expect(screen.getByText('Done · Open website').getAttribute('href')).toBe('https://example.org/page?q=1#section');
});

it('links to a downloadable archive and allows switching installation methods', () => {
  render(<WebsiteSetup />);
  fireEvent.click(screen.getByText('Install extension'));
  expect(screen.getByText('Download extension ZIP').getAttribute('href')).toMatch(/review\/gavel-extension.zip$/);
  fireEvent.click(screen.getByText('Back'));
  expect(screen.getByText('Set up bookmarklet')).toBeTruthy();
});
