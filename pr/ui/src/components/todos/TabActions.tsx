import type { ReactNode } from 'react';
import { createPortal } from 'react-dom';

/** A tab's own actions, drawn in the todo's header (slot) where it has room for them, else in the tab. */
export function TabActions({ slot, children }: { slot: HTMLElement | null; children: ReactNode }) {
  return slot ? createPortal(children, slot) : <div className="ml-auto flex flex-wrap items-center gap-1.5">{children}</div>;
}
