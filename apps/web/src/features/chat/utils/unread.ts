import type { ChatMessage } from "../api/chat-api";

/**
 * Messages from others after seq `after` (US-10.1 AC12, [C #65]): what the
 * red dot on the 💬 button counts while the chat is closed. Mine never
 * count, and older pages loading above (smaller seqs) are not news.
 */
export function countNewFromOthers(
  messages: readonly ChatMessage[],
  after: number,
  meId: string | undefined,
): number {
  return messages.filter((m) => m.seq > after && m.sender.id !== meId).length;
}

/** Above this many the dot says "99+" ([C #65]). */
export const UNREAD_CAP = 99;

/**
 * The loaded latest page starts after the marker and an older page is left:
 * more unread may be beyond it (the dot never loads pages to find out).
 * Seqs count up one by one in a club, so a page that starts right after the
 * marker leaves nothing out.
 */
export function mayHaveOlderUnread(
  messages: readonly ChatMessage[],
  marker: number,
  hasOlderPage: boolean,
): boolean {
  const oldest = messages.at(0)?.seq;
  return hasOlderPage && oldest !== undefined && oldest > marker + 1;
}

/**
 * The dot's text: the count up to 99, then "99+"; "50+" when more may be
 * beyond the loaded page; nothing at 0.
 */
export function unreadBadge(count: number, more = false): string | null {
  if (count <= 0) return null;
  if (count > UNREAD_CAP) return `${String(UNREAD_CAP)}+`;
  return more ? `${String(count)}+` : String(count);
}

/** The 💬 button's name with the count: "เปิดแชท (มีข้อความใหม่ 2 ข้อความ)". */
export function unreadLabel(count: number, more = false): string {
  if (count <= 0) return "เปิดแชท";
  const n = Math.min(count, UNREAD_CAP);
  const atLeast = more || count > UNREAD_CAP;
  return `เปิดแชท (มีข้อความใหม่ ${String(n)} ข้อความ${atLeast ? "ขึ้นไป" : ""})`;
}
