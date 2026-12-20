import { useCallback, useEffect, useState } from 'react';
import { fetchFixtureListing, type FixtureEditListing } from '../fixture-edit';

export interface FixtureEditState {
  /** The editor's files; null until loaded, and when the server serves no editor. */
  listing: FixtureEditListing | null;
  /** The server serves the editor (`gavel fixtures --ui --edit`). */
  enabled: boolean;
  error?: string;
  reload: () => void;
}

/** Loads the fixture editor's file listing once, and again on reload. */
export function useFixtureEdit(scope: { runId?: string }): FixtureEditState {
  const [listing, setListing] = useState<FixtureEditListing | null>(null);
  const [error, setError] = useState<string | undefined>();
  const [generation, setGeneration] = useState(0);

  useEffect(() => {
    let live = true;
    fetchFixtureListing(scope).then(
      next => { if (live) { setListing(next); setError(undefined); } },
      (e: unknown) => { if (live) setError(e instanceof Error ? e.message : String(e)); },
    );
    return () => { live = false; };
  }, [scope, generation]);

  const reload = useCallback(() => setGeneration(g => g + 1), []);
  return { listing, enabled: listing !== null, ...(error ? { error } : {}), reload };
}
