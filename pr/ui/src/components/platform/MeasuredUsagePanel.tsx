// An organization's measured CPU and memory, sampled from substrate's Prometheus through Mission
// Control: platform admins see any organization's, an organization's admins their own.
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { UiChartBar } from '@flanksource/clicky-ui/icons';
import { meQuery } from '../oneShotQueries';
import { SettingsDisclosure } from '../settings/SettingsDisclosure';
import { MetricsViewPanel } from './SubstrateMetricsPanel';

const sampled = 'Usage is sampled from substrate every 15 seconds; budgets count each run\'s size for as long as it runs.';

// MeasuredUsagePanel shows org's measured use to a platform admin.
export function MeasuredUsagePanel({ org }: { org: string }) {
  return (
    <MetricsViewPanel
      heading="Measured CPU and memory"
      source={`measured-usage/${org}`}
      url={`/api/platform/orgs/${encodeURIComponent(org)}/measured-usage`}
      context="load the organization's measured CPU and memory"
      note={sampled}
    />
  );
}

// OwnMeasuredUsage shows an organization admin their organization's measured use behind a closed
// disclosure, asking for it only once opened, and members nothing.
export function OwnMeasuredUsage() {
  const me = useQuery(meQuery());
  const [open, setOpen] = useState(false);
  if (me.data?.org.role !== 'org:admin') return null;
  return (
    <div className="border-t border-border">
      <SettingsDisclosure icon={<UiChartBar />} title="CPU and memory samples" value="Every 15 seconds" onOpenChange={setOpen}>
        {open && (
          <div className="text-sm text-foreground [&_.text-xs]:text-[13px] [&_details]:overflow-x-auto">
            <MetricsViewPanel
              heading="Measured CPU and memory"
              source="measured-usage"
              url="/api/usage/measured"
              context="load the organization's measured CPU and memory"
              note={sampled}
            />
          </div>
        )}
      </SettingsDisclosure>
    </div>
  );
}
