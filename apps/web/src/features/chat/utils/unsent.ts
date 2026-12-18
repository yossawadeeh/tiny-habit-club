import { TAB_DRAFTS_PREFIX } from "@/lib/tab-drafts";

/** A message of mine the server hasn't confirmed: kept so it never disappears silently (E7). */
export interface UnsentMessage {
  clientMsgId: string;
  body: string;
  createdAt: string;
}

// Under the tab-drafts prefix: logging out clears it (clearTabDrafts).
const key = (userId: string, clubId: string) =>
  `${TAB_DRAFTS_PREFIX}chat.unsent.${userId}.${clubId}`;

/**
 * Unsent messages of this tab, kept in sessionStorage: when the session
 * can't be renewed the app goes to Login (E7), and coming back shows them
 * again as failed, to send again with the same id (no duplicate, E9).
 */
export function loadUnsent(userId: string | undefined, clubId: string): UnsentMessage[] {
  if (!userId) return [];
  try {
    const raw = sessionStorage.getItem(key(userId, clubId));
    const list: unknown = raw ? JSON.parse(raw) : [];
    if (!Array.isArray(list)) return [];
    return list.filter(
      (m): m is UnsentMessage =>
        typeof m === "object" &&
        m !== null &&
        typeof (m as UnsentMessage).clientMsgId === "string" &&
        typeof (m as UnsentMessage).body === "string" &&
        typeof (m as UnsentMessage).createdAt === "string",
    );
  } catch {
    return [];
  }
}

export function saveUnsent(
  userId: string | undefined,
  clubId: string,
  list: UnsentMessage[],
): void {
  if (!userId) return;
  try {
    if (list.length === 0) sessionStorage.removeItem(key(userId, clubId));
    else
      sessionStorage.setItem(
        key(userId, clubId),
        JSON.stringify(
          list.map(({ clientMsgId, body, createdAt }) => ({ clientMsgId, body, createdAt })),
        ),
      );
  } catch {
    // Storage full or blocked: the message still shows while the page is open.
  }
}
