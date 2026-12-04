import { useCallback, useEffect, useRef, useState } from "react";

// facet renders a diagram at a fixed canvas width with its arrows baked in, so
// the page scales the whole iframe to the column rather than reflowing it.
//
// `src` is the already-resolved URL of a `facet html` render (Rspress:
// withBase('/diagrams/x.html')). `width` is the canvas width the template declares.
// The frame re-measures when its column becomes visible, so a figure that loads
// inside a hidden breakpoint variant gets its height once it is shown.
export function DiagramFrame({ src, width, title, className }: { src: string; width: number; title: string; className?: string }) {
  const wrapperRef = useRef<HTMLDivElement>(null);
  const frameRef = useRef<HTMLIFrameElement>(null);
  const [scale, setScale] = useState(1);
  const [height, setHeight] = useState(0);

  const measureIfLoaded = useCallback(
    (requireLoaded: boolean) => {
      const document = frameRef.current?.contentDocument;
      if (requireLoaded && !(document?.readyState === "complete" && document.body?.childElementCount)) return;
      const root = document?.getElementById("facet-root");
      if (!document?.body || !root) throw new Error(`diagram ${src} has no #facet-root; re-render it with facet html`);
      document.body.style.margin = "0";
      setHeight(Math.ceil(root.getBoundingClientRect().height));
    },
    [src],
  );

  useEffect(() => {
    const wrapper = wrapperRef.current;
    if (!wrapper) return;
    const observer = new ResizeObserver(([entry]) => {
      const columnWidth = entry!.contentRect.width;
      setScale(Math.min(1, columnWidth / width));
      if (columnWidth > 0) measureIfLoaded(true);
    });
    observer.observe(wrapper);
    return () => observer.disconnect();
  }, [width, measureIfLoaded]);

  // A statically rendered page can finish loading the iframe before React
  // hydrates and attaches onLoad, so measure now if it is already complete.
  useEffect(() => {
    measureIfLoaded(true);
  }, [measureIfLoaded]);

  return (
    <div
      ref={wrapperRef}
      className={`w-full overflow-hidden rounded-card border border-night-edge ${className ?? ""}`}
      style={{ height: height * scale || undefined }}
    >
      <iframe
        ref={frameRef}
        src={src}
        title={title}
        onLoad={() => measureIfLoaded(false)}
        // Static diagram HTML: same origin so the frame can be measured, no scripts.
        sandbox="allow-same-origin"
        scrolling="no"
        className="block border-0"
        style={{ width, height: height || 600, transform: `scale(${scale})`, transformOrigin: "0 0" }}
      />
    </div>
  );
}
