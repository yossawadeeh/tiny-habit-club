import { useCallback, useEffect, useRef, useState } from "react";
import { useClubPresence } from "@/hooks/use-club-presence";
import {
  sendOnClubSocket,
  useClubSocketMessages,
  useClubSocketState,
} from "@/hooks/use-club-socket";
import type { SocketMessage } from "@/service/club-socket";

/** Someone typing shows for this long after their last chat.typing (US-10.1 AC10). */
export const TYPING_EXPIRE_MS = 5_000;
/**
 * At most one chat.typing from me per this long (RT-W12 lets one through per
 * 3 s: a little more than that keeps every one from being dropped as early,
 * and is still well within the 5 s others show it for).
 */
export const TYPING_SEND_MS = 3_200;

/**
 * A chat.typing from a member within this long after their chat.message is
 * ignored: typing and messages travel on separate channels, so a typing sent
 * just before the message can arrive just after it and would show them again
 * for 5 s.
 */
export const TYPING_AFTER_MESSAGE_MS = 1_500;

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null;
}

/** The member a chat.typing is about. */
function typerOf(m: SocketMessage): string | null {
  return isObject(m.payload) && typeof m.payload.memberId === "string" ? m.payload.memberId : null;
}

/** The sender of a chat.message. */
function senderOf(m: SocketMessage): string | null {
  const sender = isObject(m.payload) ? m.payload.sender : null;
  return isObject(sender) && typeof sender.id === "string" ? sender.id : null;
}

/**
 * Who is typing in the club's chat, and my own typing (task 041, US-10.1
 * AC10, RT-W12). Typing is only a hint: nothing about it is stored or comes
 * back after a reconnect.
 *
 * - typing: the other members typing, oldest first. One stays for 5 s after
 *   its last chat.typing; it goes at once when their message arrives (and a
 *   chat.typing that overtook the message is ignored for 1.5 s), when
 *   they go offline (presence), or when the socket isn't open any more.
 * - notifyTyping: call on each change of a non-empty box; sends chat.typing
 *   at most once per TYPING_SEND_MS, and only when the socket is open.
 * - stopTyping: call when the message is sent, so the next typing goes out at
 *   once.
 */
export function useChatTyping(clubId: string, meId: string | undefined) {
  const socket = useClubSocketState(clubId);
  const presence = useClubPresence(clubId);
  const [typing, setTyping] = useState<string[]>([]);
  const timers = useRef(new Map<string, ReturnType<typeof setTimeout>>());
  const lastSent = useRef<number | null>(null);
  // When each member's last chat.message arrived (Date.now, so fake timers move it).
  const lastMessageAt = useRef(new Map<string, number>());

  const drop = useCallback((id: string) => {
    clearTimeout(timers.current.get(id));
    if (!timers.current.delete(id)) return;
    setTyping((ids) => ids.filter((x) => x !== id));
  }, []);

  const dropAll = useCallback(() => {
    for (const t of timers.current.values()) clearTimeout(t);
    timers.current.clear();
    setTyping((ids) => (ids.length === 0 ? ids : []));
  }, []);

  // Timers go with the page (and with the club, when it is reused for another).
  useEffect(() => {
    lastSent.current = null;
    const messages = lastMessageAt.current;
    return () => {
      messages.clear();
      dropAll();
    };
  }, [clubId, dropAll]);

  const onMessage = useCallback(
    (m: SocketMessage) => {
      if (m.type === "chat.typing") {
        const id = typerOf(m);
        if (id === null || id === meId) return;
        const at = lastMessageAt.current.get(id);
        if (at !== undefined && Date.now() - at < TYPING_AFTER_MESSAGE_MS) return;
        clearTimeout(timers.current.get(id));
        timers.current.set(
          id,
          setTimeout(() => {
            drop(id);
          }, TYPING_EXPIRE_MS),
        );
        setTyping((ids) => (ids.includes(id) ? ids : [...ids, id]));
      } else if (m.type === "chat.message") {
        const id = senderOf(m);
        if (id === null) return;
        lastMessageAt.current.set(id, Date.now());
        drop(id);
      }
    },
    [meId, drop],
  );
  useClubSocketMessages(clubId, onMessage);

  // Typing isn't replayed on a new connection: what was shown is stale.
  useEffect(() => {
    if (socket.status !== "open") dropAll();
  }, [socket.status, socket.opens, dropAll]);

  // A member who was online and no longer is (offline, or left) stopped typing.
  const seen = useRef(presence.members);
  useEffect(() => {
    const before = seen.current;
    seen.current = presence.members;
    for (const id of [...timers.current.keys()]) {
      if (before.get(id)?.online === true && presence.members.get(id)?.online !== true) drop(id);
    }
  }, [presence.members, drop]);

  const notifyTyping = useCallback(() => {
    const elapsed = lastSent.current === null ? null : Date.now() - lastSent.current;
    if (elapsed !== null && elapsed >= 0 && elapsed < TYPING_SEND_MS) return;
    if (sendOnClubSocket(clubId, { type: "chat.typing" })) lastSent.current = Date.now();
  }, [clubId]);

  const stopTyping = useCallback(() => {
    lastSent.current = null;
  }, []);

  return { typing, notifyTyping, stopTyping };
}
