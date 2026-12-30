export function nextPage() {
  const requested = new URLSearchParams(location.search).get('next') ?? '/';
  if(!URL.canParse(requested, location.origin)) return '/';
  const next = new URL(requested, location.origin);
  return next.origin === location.origin ? next.href : '/';
}
