import { createBrowserPreview } from "@flanksource/facet/browser-preview";

export type SharedPreview = { preview: ReturnType<typeof createBrowserPreview>; container: HTMLDivElement };

let shared: SharedPreview | undefined;
let owner: HTMLElement | undefined;

/**
 * The editor's one browser preview, kept for the page's lifetime so moving
 * between files reuses its runtime frame instead of booting a new one. Its
 * container lives on <body>: re-parenting an iframe reloads it, so the
 * container is laid over the mounted preview's placeholder instead.
 */
export function sharedPreview(): SharedPreview {
  if (shared) return shared;
  const container = document.createElement("div");
  container.dataset.sharedPreview = "";
  container.style.cssText = "position:fixed;z-index:1;display:none;flex-direction:column;min-height:0";
  document.body.append(container);
  shared = { preview: createBrowserPreview(), container };
  return shared;
}

/** The placeholder's box, as the fixed-position style that lays the container over it. */
export function overlayStyle(rect: Pick<DOMRect, "top" | "left" | "width" | "height">): Record<"top" | "left" | "width" | "height" | "display", string> {
  return { top: `${rect.top}px`, left: `${rect.left}px`, width: `${rect.width}px`, height: `${rect.height}px`, display: rect.width > 0 && rect.height > 0 ? "flex" : "none" };
}

/**
 * Shows the shared preview over `placeholder` and keeps it aligned while the
 * placeholder moves or resizes. The returned release hides it again unless a
 * newer placeholder has taken it over.
 */
export function attachPreview(placeholder: HTMLElement): () => void {
  const { container } = sharedPreview();
  owner = placeholder;
  const place = () => Object.assign(container.style, overlayStyle(placeholder.getBoundingClientRect()));
  place();
  const resize = new ResizeObserver(place);
  resize.observe(placeholder);
  window.addEventListener("resize", place);
  window.addEventListener("scroll", place, true);
  return () => {
    resize.disconnect();
    window.removeEventListener("resize", place);
    window.removeEventListener("scroll", place, true);
    if (owner !== placeholder) return;
    owner = undefined;
    container.style.display = "none";
  };
}
