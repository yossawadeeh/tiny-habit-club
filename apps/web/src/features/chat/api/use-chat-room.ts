import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  sendOnClubSocket,
  useClubSocketMessages,
  useClubSocketState,
} from "@/hooks/use-club-socket";
import { randomId } from "@/lib/uuid";
import type { SocketMessage } from "@/service/club-socket";
import { addMessage, allMessages, newestSeq, type ChatHistory } from "../utils/messages";
import { loadUnsent, saveUnsent, type UnsentMessage } from "../utils/unsent";
import type { ChatMessage } from "./chat-api";
import { chatKeys } from "./chat-keys";
import { useChatHistory } from "./use-chat-history";

/** No ack this long after sending: the message shows "ส่งไม่สำเร็จ" (US-10.1 AC6). */
export const CHAT_ACK_TIMEOUT_MS = 10_000;

/** A message of mine not confirmed yet: "กำลังส่ง…" or "ส่งไม่สำเร็จ – ลองใหม่" (AC6, RT-W4). */
export interface PendingMessage extends UnsentMessage {
  status: "sending" | "failed";
  /** The socket connection (its open count) it went out on. */
  sentOn?: number;
}

function parseMessage(payload: unknown): ChatMessage | null {
  if (typeof payload !== "object" || payload === null) return null;
  const m = payload as Partial<ChatMessage>;
  if (
    typeof m.seq !== "number" ||
    typeof m.clientMsgId !== "string" ||
    typeof m.body !== "string" ||
    typeof m.sentAt !== "string" ||
    typeof m.sender !== "object"
  ) {
    return null;
  }
  return m as ChatMessage;
}

const failAll = (ps: PendingMessage[], when: (p: PendingMessage) => boolean) =>
  ps.some((p) => p.status === "sending" && when(p))
    ? ps.map((p) => (p.status === "sending" && when(p) ? { ...p, status: "failed" as const } : p))
    : ps;

/**
 * The club's chat room on the club page's socket (task 040). History comes
 * from the API; once it is loaded, every new connection sends chat.resume
 * with the last seq received, and the server sends what came after it, in
 * order and once each (RT-W6, E8). Sending puts the message up as
 * "กำลังส่ง…" with a client id (RT-W3); chat.ack confirms it (RT-W4). It
 * fails ("ส่งไม่สำเร็จ") when the socket isn't open, on an error, after 10 s
 * without an ack, or when the connection it went out on drops; trying again
 * reuses the id, so the server never stores it twice (E9). A message that did
 * get stored comes back on the resume and stops showing as failed. Unsent
 * ones survive a trip to Login in sessionStorage (E7).
 */
export function useChatRoom(clubId: string, meId: string | undefined) {
  const qc = useQueryClient();
  const history = useChatHistory(clubId);
  const socket = useClubSocketState(clubId);
  const [live, setLive] = useState<ChatMessage[]>([]);
  const [pending, setPending] = useState<PendingMessage[]>(() =>
    loadUnsent(meId, clubId).map((m) => ({ ...m, status: "failed" as const })),
  );
  // The last seq received in order (history, then chat.message): where the
  // next resume starts. Acks don't move it: an earlier message may still be
  // on its way.
  const lastSeq = useRef(0);
  // The connection (open count) chat.resume was sent on.
  const resumedOn = useRef(0);
  const opensRef = useRef(socket.opens);
  const timers = useRef(new Map<string, ReturnType<typeof setTimeout>>());

  const messages = useMemo(() => allMessages(history.data, live), [history.data, live]);
  // Mine that reached the server (history or live) aren't pending, whatever the state says.
  const visiblePending = useMemo(() => {
    const stored = new Set(messages.filter((m) => m.sender.id === meId).map((m) => m.clientMsgId));
    return pending.filter((p) => !stored.has(p.clientMsgId));
  }, [messages, pending, meId]);

  useEffect(() => {
    saveUnsent(meId, clubId, visiblePending);
  }, [meId, clubId, visiblePending]);

  useEffect(() => {
    const all = timers.current;
    return () => {
      for (const t of all.values()) clearTimeout(t);
      all.clear();
    };
  }, []);

  const settle = useCallback((clientMsgId: string) => {
    clearTimeout(timers.current.get(clientMsgId));
    timers.current.delete(clientMsgId);
    setPending((ps) => ps.filter((p) => p.clientMsgId !== clientMsgId));
  }, []);

  const fail = useCallback((clientMsgId: string) => {
    clearTimeout(timers.current.get(clientMsgId));
    timers.current.delete(clientMsgId);
    setPending((ps) => failAll(ps, (p) => p.clientMsgId === clientMsgId));
  }, []);

  const resume = useCallback(
    (data: ChatHistory | undefined) => {
      if (data) lastSeq.current = Math.max(lastSeq.current, newestSeq(data));
      sendOnClubSocket(clubId, { type: "chat.resume", payload: { afterSeq: lastSeq.current } });
    },
    [clubId],
  );

  const newest = history.data ? newestSeq(history.data) : null;
  // Each new connection, once the history is in: resume from the last seq.
  useEffect(() => {
    opensRef.current = socket.opens;
    // What went out on an earlier connection (or with none open) and isn't
    // acked failed; if the server did store it, the resume brings it back.
    setPending((ps) => failAll(ps, (p) => socket.status !== "open" || p.sentOn !== socket.opens));
    if (newest === null || socket.status !== "open" || resumedOn.current === socket.opens) return;
    resumedOn.current = socket.opens;
    resume(qc.getQueryData<ChatHistory>(chatKeys.history(clubId)));
  }, [newest, socket.status, socket.opens, resume, qc, clubId]);

  // Too much missed, or our last seq is past the club's: load the latest page
  // again (older ones on scrolling) and resume from it. The live messages go:
  // between them and the new latest page there may be messages we never got,
  // and older pages bring them back in order. The last seq goes too, so the
  // resume starts from the new page, not from a seq the server refused.
  const resync = useCallback(async () => {
    const key = chatKeys.history(clubId);
    setLive([]);
    lastSeq.current = 0;
    await qc.cancelQueries({ queryKey: key });
    qc.setQueryData<ChatHistory>(key, (d) =>
      d ? { pages: d.pages.slice(0, 1), pageParams: d.pageParams.slice(0, 1) } : d,
    );
    await qc.invalidateQueries({ queryKey: key });
    const opens = opensRef.current;
    if (resumedOn.current === opens) resume(qc.getQueryData<ChatHistory>(key));
  }, [qc, clubId, resume]);

  const onMessage = useCallback(
    (m: SocketMessage) => {
      if (m.type === "chat.message" || m.type === "chat.ack") {
        const msg = parseMessage(m.payload);
        if (!msg) return;
        if (m.type === "chat.message") lastSeq.current = Math.max(lastSeq.current, msg.seq);
        setLive((l) => addMessage(l, msg));
        if (m.type === "chat.ack" && m.id) settle(m.id);
        else if (msg.sender.id === meId) settle(msg.clientMsgId);
      } else if (m.type === "error" && m.id) {
        fail(m.id);
      } else if (m.type === "chat.resync") {
        void resync();
      }
    },
    [meId, settle, fail, resync],
  );
  useClubSocketMessages(clubId, onMessage);

  const transmit = useCallback(
    (p: UnsentMessage) => {
      const sent = sendOnClubSocket(clubId, {
        type: "chat.send",
        id: p.clientMsgId,
        payload: { body: p.body },
      });
      const sentOn = opensRef.current;
      setPending((ps) => {
        const next: PendingMessage = { ...p, status: sent ? "sending" : "failed", sentOn };
        return ps.some((x) => x.clientMsgId === p.clientMsgId)
          ? ps.map((x) => (x.clientMsgId === p.clientMsgId ? next : x))
          : [...ps, next];
      });
      if (!sent) return;
      clearTimeout(timers.current.get(p.clientMsgId));
      timers.current.set(
        p.clientMsgId,
        setTimeout(() => {
          fail(p.clientMsgId);
        }, CHAT_ACK_TIMEOUT_MS),
      );
    },
    [clubId, fail],
  );

  /** Sends a new message (body already checked). */
  const send = useCallback(
    (body: string) => {
      transmit({ clientMsgId: randomId(), body, createdAt: new Date().toISOString() });
    },
    [transmit],
  );

  /** Sends a failed message again with its own id (AC6, E9). */
  const retry = useCallback(
    (clientMsgId: string) => {
      const p = pending.find((x) => x.clientMsgId === clientMsgId);
      if (p) transmit(p);
    },
    [pending, transmit],
  );

  return { history, messages, pending: visiblePending, status: socket.status, send, retry };
}
