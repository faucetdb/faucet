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

/** Resolve logical paths, already-mounted paths and explicit absolute URLs. */
export function resolveExplorerURL(raw: string): URL {
  const origin = window.location.origin;
  if (/^[a-z][a-z0-9+.-]*:/i.test(raw) || raw.startsWith('//')) return new URL(raw, origin);
  const path = raw.startsWith('/') ? raw : '/' + raw;
  const pathname = path.split(/[?#]/, 1)[0];
  const mounted = BASE_PATH && (pathname === BASE_PATH || pathname.startsWith(BASE_PATH + '/'));
  return new URL(mounted ? path : appPath(path), origin);
}

/** Never send credentials outside this deployment, even on the same origin. */
export function isLocalExplorerURL(url: URL): boolean {
  return url.origin === window.location.origin && !url.username && !url.password &&
    (!BASE_PATH || url.pathname === BASE_PATH || url.pathname.startsWith(BASE_PATH + '/'));
}
