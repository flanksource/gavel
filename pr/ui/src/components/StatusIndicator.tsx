import type { ComponentType, ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Button, DropdownMenu } from '@flanksource/clicky-ui/components';
import { Version } from '@flanksource/clicky-ui/data';
import type { IconProps } from '@flanksource/clicky-ui/icons';
import { UiWarningTriangle, UiPause, UiPlay, UiSync, UiRefresh } from '@flanksource/clicky-ui/icons';
import type { HealthStatus, RateLimit, Severity } from '../types';
import { fetchJSON, queryKeys } from '../query';
import { useDocumentVisible } from '../useDocumentVisible';
import { timeAgo } from '../utils';
import { useNow } from '../useNow';
import { Spinner } from '../icons/Spinner';
import { RelativeTime } from './RelativeTime';
import type { GitScan } from './gitScanStatus';
import { gitStateAge } from './projectGitView';

// Colored dot in the PR UI header. The dropdown owns the operational status,
// PR poller controls, GitHub rate-limit details, and build versions so the app
// bar does not carry multiple competing status controls.

const POLL_INTERVAL_MS = 10_000;

const DOT_CLASS: Record<Severity, string> = {
  ok: 'bg-green-500',
  degraded: 'bg-yellow-500',
  down: 'bg-red-500',
};

const DOT_LABEL: Record<Severity, string> = {
  ok: 'All systems operational',
  degraded: 'Partial degradation',
  down: 'Service issue',
};

interface Props {
  issuesOnly?: boolean;
  onOpenChange?: (open: boolean) => void;
  fetchedAt: string;
  nextFetchIn: number;
  paused: boolean;
  rateLimit?: RateLimit;
  error?: string;
  onRefresh: () => void;
  onPause: () => void;
  networkBusy?: boolean;
  /** When the shown project's git state was scanned; absent off a project page. */
  gitScan?: GitScan | null;
}

// The Go-rendered dashboard page provides the binary and bundle identities.
const backend = typeof window !== 'undefined' ? window.__GAVEL__ : undefined;
const frontend = typeof window !== 'undefined' ? window.__GAVEL_UI__ : undefined;

export function StatusIndicator({ issuesOnly, onOpenChange, fetchedAt, nextFetchIn, paused, rateLimit, error, onRefresh, onPause, networkBusy, gitScan }: Props) {
  const visible = useDocumentVisible();
  const healthQuery = useQuery({
    queryKey: queryKeys.health(),
    queryFn: ({ signal }) => fetchJSON<HealthStatus>({
      url: '/api/status',
      signal,
      context: 'Failed to load health status',
    }),
    enabled: visible,
    staleTime: POLL_INTERVAL_MS,
    refetchInterval: visible ? POLL_INTERVAL_MS : false,
    refetchIntervalInBackground: false,
  });
  const health = healthQuery.data ?? null;
  const fetchErr = healthQuery.error instanceof Error ? healthQuery.error.message : null;
  const loadHealth = () => { void healthQuery.refetch(); };

  const syncIssue = error || (paused ? 'Sync paused' : rateLimit?.limit && rateLimit.remaining === 0 ? 'GitHub rate limit reached' : '');
  const severity = fetchErr ? 'down' : health?.overall;
  if (issuesOnly && !syncIssue && (!severity || severity === 'ok')) return null;
  const dotClass = syncIssue && severity !== 'down' ? DOT_CLASS.degraded : severity ? DOT_CLASS[severity] : 'bg-muted-foreground/40';
  const title = fetchErr ? 'Status unavailable' : syncIssue || (health ? DOT_LABEL[health.overall] : 'Loading status...');

  return (
    <DropdownMenu
      onOpenChange={onOpenChange}
      align="right"
      menuLabel="Status"
      menuClassName="w-[360px] max-w-[calc(100vw-24px)]"
      trigger={
        <Button
          variant="ghost"
          size="icon"
          type="button"
          title={title}
          aria-label="Status, sync, and version details"
          className="h-8 w-8 rounded-md text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
        >
          <span className={`h-2.5 w-2.5 rounded-full ${dotClass}`} />
        </Button>
      }
    >
      {() => (
        <div className="p-3 text-xs text-foreground">
          <Section title="Health">
            {fetchErr ? (
              <div className="text-red-500">{fetchErr}</div>
            ) : health ? (
              <div className="space-y-1.5">
                <ComponentLine label="Overall" c={{ severity: health.overall, message: DOT_LABEL[health.overall] }} />
                <ComponentLine label="Database" c={health.database} />
                <ComponentLine label="GitHub" c={health.github} />
                <div className="text-[11px] text-muted-foreground">
                  Checked <RelativeTime iso={health.checkedAt} />
                </div>
              </div>
            ) : (
              <div className="text-muted-foreground">Loading status...</div>
            )}
          </Section>

          {gitScan && (
            <Section title="Git state">
              <GitScanAge scan={gitScan} />
            </Section>
          )}

          <Section title="Rate limit">
            <RateLimitStatus rateLimit={rateLimit} />
          </Section>

          <Section title="Sync">
            <SyncStatus
              fetchedAt={fetchedAt}
              nextFetchIn={nextFetchIn}
              paused={paused}
              error={error}
              networkBusy={networkBusy}
              healthLoading={healthQuery.isFetching}
              onRefresh={onRefresh}
              onPause={onPause}
              onStatusRefresh={loadHealth}
            />
          </Section>

          <Section title="Versions" last>
            <div className="space-y-1.5">
              <VersionRow label="clicky-ui">
                <Version date={false} />
              </VersionRow>
              <VersionRow label="gavel backend">
                {backend?.version || 'unknown'}
                {backend?.commit && backend.commit !== 'unknown' && (
                  <span className="text-muted-foreground"> · {backend.commit}</span>
                )}
              </VersionRow>
              <VersionRow label="gavel frontend">
                {frontend?.version || 'dev'}
                {frontend?.commit && (
                  <span className="text-muted-foreground"> · {frontend.commit}</span>
                )}
              </VersionRow>
            </div>
          </Section>
        </div>
      )}
    </DropdownMenu>
  );
}

function Section({ title, children, last }: { title: string; children: ReactNode; last?: boolean }) {
  return (
    <div className={`${last ? '' : 'border-b border-border pb-3 mb-3'}`}>
      <div className="mb-2 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
        {title}
      </div>
      {children}
    </div>
  );
}

function GitScanAge({ scan }: { scan: GitScan }) {
  useNow();
  return (
    <div className="flex items-center justify-between gap-3" title={`Git state scanned ${new Date(scan.scannedAt).toLocaleString()}`}>
      <span className="min-w-0 truncate font-medium">{scan.project}</span>
      <span className="shrink-0 text-muted-foreground">{gitStateAge(scan.scannedAt)}</span>
    </div>
  );
}

function ComponentLine({ label, c }: { label: string; c: { severity: Severity; message: string } }) {
  return (
    <div className="flex items-start gap-2">
      <div className={`w-1.5 h-1.5 rounded-full mt-1 shrink-0 ${DOT_CLASS[c.severity]}`} />
      <div>
        <span className="font-medium text-foreground">{label}:</span>{' '}
        <span className="text-muted-foreground">{c.message}</span>
      </div>
    </div>
  );
}

function RateLimitStatus({ rateLimit }: { rateLimit?: RateLimit }) {
  if (!rateLimit) {
    return (
      <div className="space-y-1.5">
        <div className="h-2 w-full overflow-hidden rounded-full bg-muted" />
        <div className="flex items-center justify-between text-muted-foreground">
          <span>GitHub API pending</span>
          <span className="font-mono">--/--</span>
        </div>
      </div>
    );
  }

  const pct = rateLimit.limit > 0 ? Math.max(0, Math.min(100, (rateLimit.remaining / rateLimit.limit) * 100)) : 0;
  const tone = pct > 50 ? 'bg-green-500' : pct > 15 ? 'bg-yellow-500' : 'bg-red-500';
  const resetAt = new Date(rateLimit.reset * 1000).toLocaleTimeString();

  return (
    <div className="space-y-1.5">
      <div
        className="h-2 w-full overflow-hidden rounded-full bg-muted"
        title={`GitHub API (${rateLimit.resource}): ${rateLimit.remaining}/${rateLimit.limit} remaining`}
      >
        <div className={`h-full ${tone} transition-all duration-300`} style={{ width: `${pct}%` }} />
      </div>
      <div className="flex items-center justify-between gap-3">
        <span className="text-muted-foreground">{rateLimit.resource || 'core'} API</span>
        <span className="font-mono">{rateLimit.remaining}<span className="text-muted-foreground">/{rateLimit.limit}</span></span>
      </div>
      <div className="flex items-center justify-between gap-3 text-[11px] text-muted-foreground">
        <span>{rateLimit.used} used</span>
        <span>Resets {resetAt}</span>
      </div>
    </div>
  );
}

interface SyncProps {
  fetchedAt: string;
  nextFetchIn: number;
  paused: boolean;
  error?: string;
  networkBusy?: boolean;
  healthLoading: boolean;
  onRefresh: () => void;
  onPause: () => void;
  onStatusRefresh: () => void;
}

function SyncStatus({ fetchedAt, nextFetchIn, paused, error, networkBusy, healthLoading, onRefresh, onPause, onStatusRefresh }: SyncProps) {
  // Subscribe to the shared clock so 'Last synced' and the refresh countdown
  // stay live while this dropdown is open, without an App-level tick.
  useNow();
  const ago = fetchedAt ? timeAgo(fetchedAt) : 'never';
  const countdown = fetchedAt
    ? Math.max(0, nextFetchIn - Math.floor((Date.now() - new Date(fetchedAt).getTime()) / 1000))
    : nextFetchIn;

  const cfg = error
    ? { icon: UiWarningTriangle, color: 'text-red-500', label: 'Sync error' }
    : networkBusy
      ? { icon: Spinner, color: 'text-blue-500', label: 'Syncing' }
      : paused
        ? { icon: UiPause, color: 'text-yellow-500', label: 'Paused' }
        : { icon: UiSync, color: 'text-green-500', label: 'Synced' };
  const CfgIcon = cfg.icon;

  return (
    <div className="space-y-2">
      <div className="flex items-center gap-2">
        <CfgIcon className={`${cfg.color} text-sm`} />
        <div className="min-w-0 flex-1">
          <div className={`font-medium ${cfg.color}`}>{cfg.label}</div>
          <div className="text-[11px] text-muted-foreground">
            Last synced: {ago}
          </div>
        </div>
        <div className="text-right text-[11px] text-muted-foreground">
          {paused ? 'Polling paused' : countdown > 0 ? `${countdown}s` : 'Refreshing...'}
        </div>
      </div>
      {error && <div className="truncate text-red-500" title={error}>{error}</div>}
      <div className="flex items-center justify-end gap-1.5">
        <ActionButton icon={networkBusy ? Spinner : UiSync} label="Resync" onClick={onRefresh} />
        <ActionButton
          icon={paused ? UiPlay : UiPause}
          label={paused ? 'Resume' : 'Pause'}
          onClick={onPause}
        />
        <ActionButton
          icon={healthLoading ? Spinner : UiRefresh}
          label="Refresh"
          onClick={onStatusRefresh}
        />
      </div>
    </div>
  );
}

function ActionButton({ icon, label, onClick }: { icon: ComponentType<IconProps>; label: string; onClick: () => void }) {
  const Icon = icon;
  return (
    <Button
      variant="ghost"
      type="button"
      onClick={onClick}
      title={label}
      className="inline-flex h-7 items-center justify-start gap-1 rounded border border-border px-2 text-[11px] text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
    >
      <Icon className="text-xs" />
      {label}
    </Button>
  );
}

function VersionRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex items-baseline justify-between gap-4">
      <span className="whitespace-nowrap text-muted-foreground">{label}</span>
      <span className="min-w-0 text-right font-mono text-foreground">{children}</span>
    </div>
  );
}
