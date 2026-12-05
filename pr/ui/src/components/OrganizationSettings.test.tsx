// Tests that the organization settings page puts Clerk's organization profile on the page at
// /settings, with gavel's own sections beside Clerk's.
import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { ReactNode } from 'react';
import { OrganizationSettings } from './OrganizationSettings';

// Clerk's profile is a stand-in: these tests cover what the page hands Clerk, not Clerk's
// own behaviour. A section's panel isn't rendered, so no panel reads its API here.
vi.mock('@clerk/react', () => {
  const OrganizationProfile = (props: { routing?: string; path?: string; appearance?: unknown; children?: ReactNode }) => (
    <div data-testid="organization-profile" data-routing={props.routing} data-path={props.path} data-appearance={JSON.stringify(props.appearance)}>
      {props.children}
    </div>
  );
  OrganizationProfile.Page = ({ label, url }: { label: string; url: string }) => (
    <div data-testid="organization-profile-page" data-label={label} data-url={url} />
  );
  return { OrganizationProfile };
});

describe('OrganizationSettings', () => {
  it('shows the organization profile on the page, routed by path under /settings', () => {
    render(<OrganizationSettings />);
    const profile = screen.getByTestId('organization-profile');
    expect(profile.dataset.routing).toBe('path');
    expect(profile.dataset.path).toBe('/settings');
  });

  it('fills the page as the platform page does, rather than floating as a card', () => {
    render(<OrganizationSettings />);
    const { elements } = JSON.parse(screen.getByTestId('organization-profile').dataset.appearance ?? '{}');
    expect(elements.rootBox).toMatchObject({ width: '100%', height: '100%' });
    expect(elements.cardBox).toMatchObject({ width: '100%', maxWidth: 'none', height: '100%', maxHeight: 'none', boxShadow: 'none', borderRadius: 0 });
  });

  it("adds gavel's model keys, connections, usage, sandbox size and sticky sandboxes sections to Clerk's", () => {
    render(<OrganizationSettings />);
    const pages = screen.getAllByTestId('organization-profile-page');
    expect(pages.map(page => [page.dataset.label, page.dataset.url])).toEqual([
      ['Model keys', 'model-keys'], ['Connections', 'connections'], ['Usage and budgets', 'usage'],
      ['Sandbox size', 'sandbox-size'], ['Sticky sandboxes', 'sticky-sandboxes'],
    ]);
  });
});
