import type { InfiniteData } from "@tanstack/react-query";
import type { ChatMessage, ChatPage } from "../api/chat-api";

export type ChatHistory = InfiniteData<ChatPage>;

/** The newest seq of the latest history page (0 when the club has none yet). */
export function newestSeq(history: ChatHistory): number {
  const items = history.pages[0]?.items ?? [];
  return items.reduce((max, m) => Math.max(max, m.seq), 0);
}

/** list with m in seq order, unless a message with its seq is already there. */
export function addMessage(list: ChatMessage[], m: ChatMessage): ChatMessage[] {
  if (list.some((x) => x.seq === m.seq)) return list;
  const out = [...list, m];
  out.sort((a, b) => a.seq - b.seq);
  return out;
}

/** Every message once, oldest first: the loaded history pages and what came live. */
export function allMessages(history: ChatHistory | undefined, live: ChatMessage[]): ChatMessage[] {
  const bySeq = new Map<number, ChatMessage>();
  for (const page of history?.pages ?? []) for (const m of page.items) bySeq.set(m.seq, m);
  for (const m of live) if (!bySeq.has(m.seq)) bySeq.set(m.seq, m);
  return [...bySeq.values()].sort((a, b) => a.seq - b.seq);
}
