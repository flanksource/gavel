/**
 * Where a file a fixture step attached is served: GET {base}/api/step-files?path=<abs>
 * answers only paths a step of this server's runs attached. `base` is the page's API base
 * (apiBase(scope), '' at the root).
 */
export function stepFileUrl(base: string): (path: string) => string {
  return path => `${base}/api/step-files?path=${encodeURIComponent(path)}`;
}

/** A file a fixture step attached (StepContext.AttachFile), as the step's `detail.files[]` carries it. */
export interface AttachedFile {
  path: string;
  name: string;
  mime: string;
  title?: string;
}

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null && !Array.isArray(value);

/** The files a node's step attached (`detail.files`); none when it attached none. Throws on a malformed entry. */
export function attachedFiles(detail: unknown): AttachedFile[] {
  const files = isRecord(detail) ? detail.files : undefined;
  if (files === undefined || files === null) return [];
  if (!Array.isArray(files)) throw new Error(`detail.files must be an array, got ${JSON.stringify(files)}`);
  return files.map((file, index) => {
    if (!isRecord(file)) throw new Error(`detail.files[${index}] must be an object, got ${JSON.stringify(file)}`);
    for (const key of ['path', 'name', 'mime'] as const) {
      if (typeof file[key] !== 'string' || file[key] === '') throw new Error(`detail.files[${index}].${key} must be a non-empty string`);
    }
    if (file.title !== undefined && typeof file.title !== 'string') throw new Error(`detail.files[${index}].title must be a string`);
    return {
      path: file.path as string,
      name: file.name as string,
      mime: file.mime as string,
      ...(typeof file.title === 'string' ? { title: file.title } : {}),
    };
  });
}
