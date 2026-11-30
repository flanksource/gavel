/**
 * Where a file a fixture step attached is served: GET {base}/api/step-files?path=<abs>
 * answers only paths a step of this server's runs attached. `base` is the page's API base
 * (apiBase(scope), '' at the root).
 */
export function stepFileUrl(base: string): (path: string) => string {
  return path => `${base}/api/step-files?path=${encodeURIComponent(path)}`;
}
