import { render } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Icon, setFallbackIconProvider } from '@flanksource/clicky-ui/data';

vi.mock('@iconify/react', () => ({ Icon: ({ icon }: { icon: string }) => <i data-iconify={icon} /> }));

const { registerIconifyFallback } = await import('./iconifyFallback');

afterEach(() => setFallbackIconProvider(null));

describe('registerIconifyFallback', () => {
  it("draws a fixture step kind's icon name from clicky-ui's own set, offline", () => {
    registerIconifyFallback();
    const { container } = render(<Icon name="terminal" />);

    expect(container.querySelector('svg')).toBeTruthy();
    expect(container.querySelector('[data-iconify]')).toBeNull();
  });

  it('hands a name outside that set to Iconify', () => {
    registerIconifyFallback();
    const { container } = render(<Icon name="mdi:kubernetes" />);

    expect(container.querySelector('[data-iconify]')?.getAttribute('data-iconify')).toBe('mdi:kubernetes');
  });
});
