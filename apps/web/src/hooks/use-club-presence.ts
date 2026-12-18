import { useCallback, useEffect, useSyncExternalStore } from "react";
import type { SocketMessage } from "@/service/club-socket";
import { useFreshKeys } from "./use-fresh-keys";
import { sendOnClubSocket, useClubSocketMessages, useClubSocketState } from "./use-club-socket";

/** A member's presence (task 042, US-11.1): online, or when they were last seen (null = never). */
export interface MemberPresence {
  online: boolean;
  lastSeenAt: string | null;
}

/** Who is online in a club, by member id. ready: the first snapshot arrived. */
export interface ClubPresence {
  ready: boolean;
  members: ReadonlyMap<string, MemberPresence>;
}

const UNKNOWN: ClubPresence = { ready: false, members: new Map() };
const stores = new Map<string, ClubPresence>();
const storeListeners = new Map<string, Set<() => void>>();

function setPresence(clubId: string, next: ClubPresence | undefined) {
  if (next) stores.set(clubId, next);
  else stores.delete(clubId);
  for (const l of storeListeners.get(clubId) ?? []) l();
}

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null;
}

function asSeen(v: unknown): string | null {
  return typeof v === "string" ? v : null;
}

/** The club's presence after the server's message m, or undefined when m isn't about presence. */
function applyPresence(current: ClubPresence, m: SocketMessage): ClubPresence | undefined {
  const p = m.payload;
  if (!isObject(p)) return undefined;
  if (m.type === "presence.snapshot") {
    if (!Array.isArray(p.members)) return undefined;
    const members = new Map<string, MemberPresence>();
    for (const e of p.members as unknown[]) {
      if (!isObject(e) || typeof e.memberId !== "string") continue;
      members.set(e.memberId, { online: e.online === true, lastSeenAt: asSeen(e.lastSeenAt) });
    }
    return { ready: true, members };
  }
  if (typeof p.memberId !== "string") return undefined;
  const members = new Map(current.members);
  if (m.type === "presence.online") {
    members.set(p.memberId, { online: true, lastSeenAt: null });
  } else if (m.type === "presence.offline") {
    const seen = asSeen(p.lastSeenAt);
    // No last seen: not a member any more (left, removed); they drop out (RT-W9).
    if (seen === null) members.delete(p.memberId);
    else members.set(p.memberId, { online: false, lastSeenAt: seen });
  } else return undefined;
  return { ...current, members };
}

/**
 * Keeps the club's presence from its WebSocket (task 042): asks for a
 * snapshot on every new connection (presence.sync), then follows
 * presence.online / presence.offline. Call once, on the club page, next to
 * useClubSocket. While reconnecting it keeps what it knew, so a 4401
 * reconnect every 15 minutes doesn't blink the dots.
 */
export function useClubPresenceSync(clubId: string): void {
  const socket = useClubSocketState(clubId);
  const onMessage = useCallback(
    (m: SocketMessage) => {
      if (!m.type.startsWith("presence.")) return;
      const next = applyPresence(stores.get(clubId) ?? UNKNOWN, m);
      if (next) setPresence(clubId, next);
    },
    [clubId],
  );
  useClubSocketMessages(clubId, onMessage);
  useEffect(() => {
    if (socket.status === "open") sendOnClubSocket(clubId, { type: "presence.sync" });
  }, [clubId, socket.status, socket.opens]);
  useEffect(
    () => () => {
      setPresence(clubId, undefined);
    },
    [clubId],
  );
}

/** Who is online in the club being viewed (fed by useClubPresenceSync on the page). */
export function useClubPresence(clubId: string): ClubPresence {
  const subscribe = useCallback(
    (onChange: () => void) => {
      let set = storeListeners.get(clubId);
      if (!set) {
        set = new Set();
        storeListeners.set(clubId, set);
      }
      set.add(onChange);
      return () => {
        set.delete(onChange);
        if (set.size === 0) storeListeners.delete(clubId);
      };
    },
    [clubId],
  );
  return useSyncExternalStore(subscribe, () => stores.get(clubId) ?? UNKNOWN);
}

/** How many of memberIds are online (US-11.1 AC2): members only, so a leaver isn't counted. */
export function onlineCount(presence: ClubPresence, memberIds: readonly string[]): number {
  return memberIds.filter((id) => presence.members.get(id)?.online === true).length;
}

/**
 * Who came online since the presence last changed, for the dot's soft blink
 * (PRD 7.1 M6). Nobody counts until the first snapshot is in, so opening the
 * page (everyone already online) does not blink; only a presence.online after
 * that does.
 */
export function useJustOnline(presence: ClubPresence | undefined): ReadonlySet<string> {
  const ids = presence?.ready
    ? [...presence.members].filter(([, p]) => p.online).map(([id]) => id)
    : undefined;
  return useFreshKeys(ids);
}
