// Ported from Magic UI (MIT): https://magicui.design/docs/components/magic-card
// Gradient mode only; the surface is night-card and the resting border night-edge.
import { useCallback, useEffect, useRef, type PointerEvent, type ReactNode } from "react";
import { LazyMotion, domAnimation, m, useMotionTemplate, useMotionValue } from "motion/react";
import { cn } from "@/lib/utils";

interface MagicCardProps {
  children?: ReactNode;
  className?: string;
  gradientSize?: number;
  gradientColor?: string;
  gradientOpacity?: number;
  gradientFrom?: string;
  gradientTo?: string;
}

export function MagicCard({
  children,
  className,
  gradientSize = 200,
  gradientColor = "var(--color-night-raised)",
  gradientOpacity = 0.8,
  gradientFrom = "var(--color-night-rail)",
  gradientTo = "var(--color-night-rail-end)",
}: MagicCardProps) {
  const mouseX = useMotionValue(-gradientSize);
  const mouseY = useMotionValue(-gradientSize);
  const gradientSizeRef = useRef(gradientSize);

  useEffect(() => {
    gradientSizeRef.current = gradientSize;
  }, [gradientSize]);

  const reset = useCallback(() => {
    mouseX.set(-gradientSizeRef.current);
    mouseY.set(-gradientSizeRef.current);
  }, [mouseX, mouseY]);

  const handlePointerMove = useCallback(
    (e: PointerEvent<HTMLDivElement>) => {
      const rect = e.currentTarget.getBoundingClientRect();
      mouseX.set(e.clientX - rect.left);
      mouseY.set(e.clientY - rect.top);
    },
    [mouseX, mouseY],
  );

  useEffect(() => {
    reset();
    const handleGlobalPointerOut = (e: globalThis.PointerEvent) => {
      if (!e.relatedTarget) reset();
    };
    const handleVisibility = () => {
      if (document.visibilityState !== "visible") reset();
    };
    window.addEventListener("pointerout", handleGlobalPointerOut);
    window.addEventListener("blur", reset);
    document.addEventListener("visibilitychange", handleVisibility);
    return () => {
      window.removeEventListener("pointerout", handleGlobalPointerOut);
      window.removeEventListener("blur", reset);
      document.removeEventListener("visibilitychange", handleVisibility);
    };
  }, [reset]);

  const borderBackground = useMotionTemplate`
    linear-gradient(var(--color-night-card) 0 0) padding-box,
    radial-gradient(${gradientSize}px circle at ${mouseX}px ${mouseY}px,
      ${gradientFrom},
      ${gradientTo},
      var(--color-night-edge) 100%
    ) border-box
  `;
  const glowBackground = useMotionTemplate`
    radial-gradient(${gradientSize}px circle at ${mouseX}px ${mouseY}px,
      ${gradientColor},
      transparent 100%
    )
  `;

  return (
    <LazyMotion features={domAnimation}>
      <m.div
        className={cn("group relative isolate overflow-hidden rounded-[inherit] border border-transparent", className)}
        onPointerMove={handlePointerMove}
        onPointerLeave={reset}
        style={{ background: borderBackground }}
      >
        <div className="absolute inset-px z-20 rounded-[inherit] bg-night-card" />
        <m.div
          suppressHydrationWarning
          className="pointer-events-none absolute inset-px z-30 rounded-[inherit] opacity-0 transition-opacity duration-200 group-hover:opacity-100"
          style={{ background: glowBackground, opacity: gradientOpacity }}
        />
        <div className="relative z-40 h-full">{children}</div>
      </m.div>
    </LazyMotion>
  );
}
