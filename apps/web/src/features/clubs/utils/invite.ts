/** Full invite link for a token, on this site's origin. */
export function inviteUrl(token: string, origin = window.location.origin): string {
  return `${origin}/join/${encodeURIComponent(token)}`;
}

/**
 * Where login/register should send the user afterwards: back to the invite
 * page, which then joins automatically (US-1.1 AC6, US-4.3 AC3).
 */
export function joinReturnPath(token: string): string {
  return `/join/${encodeURIComponent(token)}?auto=1`;
}
