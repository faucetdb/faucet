/** Deployment prefix supplied by the Go server; absent in root/dev mode. */
export const BASE_PATH = document.querySelector<HTMLMetaElement>('meta[name="faucet-base-path"]')?.content || '';

/** Resolve a logical application path without modifying external URLs. */
export function appPath(path: string): string {
  if (!BASE_PATH || !path.startsWith('/') || path.startsWith('//')) return path;
  return BASE_PATH + path;
}

/** Convert a browser route into the logical route used by navigation state. */
export function logicalPath(path: string): string {
  if (!BASE_PATH) return path;
  if (path === BASE_PATH) return '/';
  return path.startsWith(BASE_PATH + '/') ? path.slice(BASE_PATH.length) : path;
}
