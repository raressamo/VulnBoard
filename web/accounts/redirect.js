import { currentUser } from '../shared/session.js';

export function nextPage() {
  const requested = new URLSearchParams(location.search).get('next') ?? '/';
  if(!URL.canParse(requested, location.origin)) return '/';
  const next = new URL(requested, location.origin);
  return next.origin === location.origin ? next.href : '/';
}

export async function skipIfLoggedIn() {
  const user = await currentUser().catch(() => null);
  if(user) location.replace(nextPage());
}
