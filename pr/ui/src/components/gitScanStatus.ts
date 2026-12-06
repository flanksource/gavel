import { createContext, useContext, useEffect } from 'react';

/** When the git state a project page shows was scanned, for the header's health dropdown. */
export type GitScan = { project: string; scannedAt: string };

/**
 * The dashboard shell's receiver for the shown project's git scan. Null
 * outside the shell (a pane rendered on its own), where there is no health
 * dropdown to report to.
 */
export const GitScanContext = createContext<((scan: GitScan | null) => void) | null>(null);

/** Reports scan while the calling pane is mounted, and clears it when it unmounts or has none. */
export function useReportGitScan(scan: GitScan | null) {
  const report = useContext(GitScanContext);
  const project = scan?.project ?? '';
  const scannedAt = scan?.scannedAt ?? '';
  useEffect(() => {
    if (!report) return;
    report(project && scannedAt ? { project, scannedAt } : null);
    return () => report(null);
  }, [report, project, scannedAt]);
}
