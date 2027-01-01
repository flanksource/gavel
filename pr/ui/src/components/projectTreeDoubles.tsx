import { cloneElement, type ReactElement, type ReactNode } from 'react';

interface MenuItem {
  label: ReactNode;
  group?: string;
  title?: string;
  disabled?: boolean;
  onSelect: () => void;
}

/* oxlint-disable clicky-ui/prefer-clicky-components --
   Test double for clicky-ui's DropdownMenu, shared by the
   specs that replace '@flanksource/clicky-ui/components': the real menu mounts
   floating-ui, which jsdom cannot lay out. Every item renders as a menuitem
   button, so a spec can read and press it without opening the menu. */
export function DropdownMenuDouble({ trigger, items = [], onOpenChange }: { trigger: ReactElement<{ onClickCapture?: () => void }>; items?: MenuItem[]; onOpenChange?: (open: boolean) => void }) {
  return (
    <div>
      {cloneElement(trigger, { onClickCapture: () => onOpenChange?.(true) })}
      <div role="menu">
        {items.map(item => (
          <button key={`${item.group}:${String(item.label)}`} type="button" role="menuitem" data-group={item.group} title={item.title} disabled={item.disabled} onClick={item.onSelect}>
            {item.label}
          </button>
        ))}
      </div>
    </div>
  );
}
/* oxlint-enable clicky-ui/prefer-clicky-components */
