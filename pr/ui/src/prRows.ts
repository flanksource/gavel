import { useListing } from './cacheListings';
import type { PRItem } from './types';

// Rows of the cached `prs` listing, newest activity first. Only the rows are
// cached: the poller's status (fetchedAt, paused, rate limit, viewer, error,
// config) stays on the /api/prs snapshot.
const prListingParams = { order: 'updatedAt.desc' };

export function usePRRows({ enabled = true }: { enabled?: boolean } = {}) {
  return useListing<PRItem>('prs', { params: prListingParams, enabled });
}
