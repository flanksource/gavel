import { Badge, type StaticIconComponent } from '@flanksource/clicky-ui/data';
import { UiBatteryChargingVertical, UiBatteryVerticalEmpty, UiBatteryVerticalFull, UiBatteryVerticalHigh, UiBatteryVerticalLow, UiBatteryVerticalMedium } from '@flanksource/clicky-ui/icons';
import type { TodoRunEffort } from '../../types';

type EffortPresentation = {
  icon: StaticIconComponent;
  label: string;
  className: string;
};

export function todoRunEffortPresentation(effort: string | undefined): EffortPresentation {
  switch (effort?.trim().toLowerCase()) {
    case 'low':
      return { icon: UiBatteryVerticalLow, label: 'Low', className: 'bg-sky-500/10 text-sky-800 [[data-theme=dark]_&]:text-sky-300' };
    case 'medium':
      return { icon: UiBatteryVerticalMedium, label: 'Medium', className: 'bg-emerald-500/10 text-emerald-800 [[data-theme=dark]_&]:text-emerald-300' };
    case 'high':
      return { icon: UiBatteryVerticalHigh, label: 'High', className: 'bg-amber-500/10 text-amber-800 [[data-theme=dark]_&]:text-amber-300' };
    case 'xhigh':
      return { icon: UiBatteryVerticalFull, label: 'XHigh', className: 'bg-orange-500/10 text-orange-800 [[data-theme=dark]_&]:text-orange-300' };
    case 'max':
      return { icon: UiBatteryChargingVertical, label: 'Max', className: 'bg-rose-500/10 text-rose-800 [[data-theme=dark]_&]:text-rose-300' };
    case 'ultra':
      return { icon: UiBatteryChargingVertical, label: 'Ultra', className: 'bg-gradient-to-r from-fuchsia-500/50 via-cyan-500/50 to-amber-400/50 text-foreground' };
    default:
      return { icon: UiBatteryVerticalEmpty, label: 'Fixed', className: '' };
  }
}

export function TodoRunEffortBadge({ effort, className = '' }: { effort: TodoRunEffort | undefined; className?: string }) {
  const { icon, label, className: colors } = todoRunEffortPresentation(effort);
  return (
    <span className={`inline-flex shrink-0 ${className}`} title={`Effort: ${label}`}>
      <Badge size="xs" className={colors} icon={icon}>{label}</Badge>
    </span>
  );
}
