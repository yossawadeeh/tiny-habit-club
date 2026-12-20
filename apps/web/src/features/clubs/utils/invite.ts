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

/** The in-app join page of an invite token (the token is already checked, see parseInviteToken). */
export function joinPath(token: string): string {
  return `/join/${encodeURIComponent(token)}`;
}

// What the server makes is 22 URL-safe characters (16 random bytes, base64url);
// the range leaves room for a longer token later and still turns plain words away.
const TOKEN_PATTERN = /^[A-Za-z0-9_-]{16,128}$/;
// A link without its http(s):// ("tinyhabit.club/join/…", "localhost:5173/join/…") or just "/join/…".
const SCHEMELESS_LINK = /^(?:[^\s:/?#@\\]+(?::\d+)?)?\/join\//;

/**
 * Reads the invite token from what a user pasted (task 062, US-4.3 AC9): a link
 * (http/https, any host, with or without a trailing slash, query or hash), a link
 * without the scheme, or the bare token. Only the token is taken from it, so the
 * host is never visited; the caller goes to its own `/join/<token>` page.
 * Returns null when nothing can be read safely.
 */
export function parseInviteToken(input: string): string | null {
  const text = input.trim();
  if (!text || /\s/.test(text)) return null;
  if (TOKEN_PATTERN.test(text)) return text;

  let link = text;
  if (!/^https?:\/\//i.test(link)) {
    if (!SCHEMELESS_LINK.test(link)) return null;
    link = link.startsWith("/") ? `https://invite.invalid${link}` : `https://${link}`;
  }
  let url: URL;
  try {
    url = new URL(link);
  } catch {
    return null;
  }
  if (url.username || url.password) return null;

  const segments = url.pathname.replace(/\/$/, "").split("/");
  // ["", "join", "<token>"]: nothing before /join and nothing after the token.
  if (segments.length !== 3 || segments[0] !== "" || segments[1] !== "join") return null;
  let token: string;
  try {
    token = decodeURIComponent(segments[2] ?? "");
  } catch {
    return null;
  }
  return TOKEN_PATTERN.test(token) ? token : null;
}
