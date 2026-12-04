// The facet night palette, shared with docs/src/styles/night.css and the
// diagram-designer night theme. Change both sides or neither.
//
// Layout is inline styles: the house reference template found that a facet
// template's own Tailwind utilities were not generated (facet 0.1.75), so this
// figure does not depend on them.
import type { ComponentType, CSSProperties, ReactNode } from "react";

export const NIGHT = {
  bg: "#0b1023",
  grid: "rgba(148,163,184,0.07)",
  card: "#151b33",
  hub: "#11173a",
  edge: "#2a3354",
  text: "#f8fafc",
  muted: "#94a3b8",
  rail: "#6366f1",
  railEnd: "#a855f7",
  green: "#4ade80",
  purple: "#a78bfa",
  orange: "#fb923c",
};

export const MONO = '"Fira Code", "JetBrains Mono", ui-monospace, monospace';
export const SANS = "Inter, ui-sans-serif, system-ui, sans-serif";

export type Glyph = ComponentType<{ className?: string; style?: CSSProperties }>;

export const row = (gap: number): CSSProperties => ({ display: "flex", alignItems: "center", gap });
export const column = (gap: number): CSSProperties => ({ display: "flex", flexDirection: "column", gap });

export function canvas(width: number): CSSProperties {
  return {
    width,
    boxSizing: "border-box",
    backgroundColor: NIGHT.bg,
    backgroundImage: `linear-gradient(${NIGHT.grid} 1px, transparent 1px), linear-gradient(90deg, ${NIGHT.grid} 1px, transparent 1px)`,
    backgroundSize: "28px 28px",
    fontFamily: SANS,
    // A fixed line-height keeps box heights identical whichever fallback font
    // the viewer has, so the arrows baked at render time still meet the boxes.
    lineHeight: 1.4,
  };
}

export function Card({ id, label, color, width, children }: { id: string; label: string; color: string; width: number | string; children: ReactNode }) {
  return (
    <div
      id={id}
      style={{ position: "relative", width, boxSizing: "border-box", padding: "24px 18px 18px", borderRadius: 12, border: `1px solid ${NIGHT.edge}`, backgroundColor: NIGHT.card }}
    >
      <span
        style={{
          position: "absolute",
          top: -9,
          left: 12,
          padding: "0 6px",
          borderRadius: 4,
          backgroundColor: NIGHT.bg,
          color,
          fontFamily: MONO,
          fontSize: 11,
          fontWeight: 600,
          letterSpacing: "0.14em",
          textTransform: "uppercase",
        }}
      >
        {label}
      </span>
      {children}
    </div>
  );
}

// Brand logos sit on a night-text tile; generic glyphs on a tile in the role colour.
export function Tile({ icon: Icon, label, color, logo, size = 40, labelSize = 11 }: { icon: Glyph; label: string; color: string; logo?: boolean; size?: number; labelSize?: number }) {
  return (
    <div style={{ ...column(6), alignItems: "center" }}>
      <span
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          width: size,
          height: size,
          borderRadius: 8,
          backgroundColor: logo ? NIGHT.text : color,
          color: NIGHT.bg,
        }}
      >
        <Icon style={{ width: size * 0.6, height: size * 0.6 }} />
      </span>
      <span style={{ fontFamily: MONO, fontSize: labelSize, color: NIGHT.muted, whiteSpace: "nowrap" }}>{label}</span>
    </div>
  );
}

export function Title({ children, size = 15 }: { children: ReactNode; size?: number }) {
  return <div style={{ marginBottom: 14, fontSize: size, fontWeight: 600, color: NIGHT.text }}>{children}</div>;
}

export function Line({ children, size = 13 }: { children: ReactNode; size?: number }) {
  return <div style={{ fontSize: size, lineHeight: 1.45, color: NIGHT.muted }}>{children}</div>;
}

export function Chip({ children, color = NIGHT.muted, size = 11 }: { children: ReactNode; color?: string; size?: number }) {
  return (
    <span style={{ padding: "2px 8px", borderRadius: 999, border: `1px solid ${NIGHT.edge}`, fontFamily: MONO, fontSize: size, color, whiteSpace: "nowrap" }}>{children}</span>
  );
}

export function Output({ icon: Icon, title, detail, size = 14 }: { icon: Glyph; title: string; detail: string; size?: number }) {
  return (
    <div style={{ ...row(12), padding: "10px 12px", borderRadius: 10, border: `1px solid ${NIGHT.edge}`, backgroundColor: NIGHT.bg }}>
      <span style={{ display: "flex", alignItems: "center", justifyContent: "center", width: 34, height: 34, flexShrink: 0, borderRadius: 8, backgroundColor: NIGHT.text, color: NIGHT.bg }}>
        <Icon style={{ width: 20, height: 20 }} />
      </span>
      <div>
        <div style={{ fontSize: size, fontWeight: 600, color: NIGHT.text }}>{title}</div>
        <div style={{ fontSize: size - 2, color: NIGHT.muted }}>{detail}</div>
      </div>
    </div>
  );
}

export function Hub({ id, icon: Icon, width, children }: { id: string; icon: Glyph; width: number | string; children: ReactNode }) {
  return (
    <div
      id={id}
      style={{
        ...column(12),
        alignItems: "center",
        width,
        boxSizing: "border-box",
        padding: "24px 14px",
        borderRadius: 18,
        border: `2px solid ${NIGHT.rail}`,
        backgroundColor: NIGHT.hub,
        boxShadow: `0 0 56px ${NIGHT.rail}55`,
      }}
    >
      <span
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          width: 52,
          height: 52,
          borderRadius: 12,
          backgroundImage: `linear-gradient(135deg, ${NIGHT.rail}, ${NIGHT.railEnd})`,
        }}
      >
        <Icon style={{ width: 30, height: 30, color: NIGHT.text }} />
      </span>
      <div style={{ fontFamily: MONO, fontSize: 22, fontWeight: 600, color: NIGHT.text }}>gavel</div>
      {children}
    </div>
  );
}
