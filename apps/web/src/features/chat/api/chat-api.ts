import { api } from "@/service/api";
import type { ItemEnvelope } from "@/service/envelope";

/** Who sent a message, as they are now (US-10.1 AC3, E11); hasLeft: no longer a member (AC11). */
export interface ChatSender {
  id: string;
  displayName: string;
  avatarUrl: string | null;
  hasLeft: boolean;
}

/**
 * One chat message, the same in the history and on the socket (chat.ack,
 * chat.message). seq orders the club's messages as the server received them
 * (AC5); clientMsgId is the id the sender's client gave it (RT-W3).
 */
export interface ChatMessage {
  seq: number;
  clientMsgId: string;
  body: string;
  sentAt: string;
  sender: ChatSender;
}

/** 50 messages, oldest first; nextBefore is the cursor of the older page (null = the first message is in). */
export interface ChatPage {
  items: ChatMessage[];
  nextBefore: string | null;
}

export async function getChatMessages(
  clubId: string,
  before?: string,
  signal?: AbortSignal,
): Promise<ChatPage> {
  const res = await api.get<ItemEnvelope<ChatPage>>(
    `/clubs/${encodeURIComponent(clubId)}/messages`,
    { params: before ? { before } : undefined, signal },
  );
  return res.data.data.item;
}
