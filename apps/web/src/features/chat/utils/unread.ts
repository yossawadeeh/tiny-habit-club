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

/** The dot's text: the count up to 9, then "9+"; nothing at 0. */
export function unreadBadge(count: number): string | null {
  if (count <= 0) return null;
  return count > 9 ? "9+" : String(count);
}
