import type { QueryClient } from '@tanstack/react-query';
import { invalidateListing, useListing } from './cacheListings';
import type { Project } from './types';

// Rows of the cached `projects` listing, hidden ones included: the project
// picker lists them so they can be shown again, and every other surface filters
// on `hidden` itself. `hidden` and `repoIcon` are the caller's own.
export function useProjectRows({ enabled = true }: { enabled?: boolean } = {}) {
  return useListing<Project>('projects', { enabled });
}

/** Refetches the project listing after a change its change feed cannot see, such as a per-caller `hidden` flag. */
export function invalidateProjects(client: QueryClient) {
  return invalidateListing(client, 'projects');
}

// The projects payload is read directly by the sidebar (project.repos[0]) and by
// the process and settings dialogs, so its shape is checked here rather than
// trusted: a malformed entry fails loudly instead of throwing mid-render and
// unmounting the app.
export function parseProjects(payload: unknown): Project[] {
  if (!Array.isArray(payload)) throw new Error('Load projects: invalid response');
  for (const project of payload) {
    if (!project || typeof project !== 'object'
      || typeof project.name !== 'string'
      || typeof project.dir !== 'string'
      || !Array.isArray(project.repos)) {
      throw new Error('Load projects: invalid project');
    }
  }
  return payload as Project[];
}
