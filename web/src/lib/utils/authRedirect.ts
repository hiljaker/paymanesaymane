export function resolveNextPath(search: string): string {
  const next = new URLSearchParams(search).get("next");
  if (!next || !next.startsWith("/") || next.startsWith("//") || next.startsWith("/auth/")) {
    return "/dashboard";
  }
  return next;
}

export function currentLoginPath(): string {
  if (typeof window === "undefined") {
    return "/auth/login";
  }
  const current = `${window.location.pathname}${window.location.search}`;
  if (current.startsWith("/auth/")) {
    return "/auth/login";
  }
  return `/auth/login?next=${encodeURIComponent(current)}`;
}
