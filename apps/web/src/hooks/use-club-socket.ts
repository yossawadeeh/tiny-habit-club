import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react";
import {
  openClubSocket,
  type ClubSocketHandle,
  type SocketEndReason,
  type SocketMessage,
  type SocketStatus,
} from "@/service/club-socket";

export type ClubSocketListener = (message: SocketMessage) => void;

// Listeners per club. Chat (040) and presence (042) subscribe here, so no
// feature imports another.
const listeners = new Map<string, Set<ClubSocketListener>>();

/** Lets a feature hear the club page's WebSocket messages. Pass a stable listener (useCallback). */
export function useClubSocketMessages(clubId: string, listener: ClubSocketListener): void {
  useEffect(() => {
    let set = listeners.get(clubId);
    if (!set) {
      set = new Set();
      listeners.set(clubId, set);
    }
    set.add(listener);
    return () => {
      set.delete(listener);
      if (set.size === 0) listeners.delete(clubId);
    };
  }, [clubId, listener]);
}

/**
 * The club socket's state for features: its status and how many times it has
 * opened. Each open is a new connection that starts with nothing, so chat
 * resumes on it (task 040).
 */
export interface ClubSocketState {
  status: SocketStatus;
  opens: number;
}

const NOT_OPEN: ClubSocketState = { status: "connecting", opens: 0 };
const states = new Map<string, ClubSocketState>();
const stateListeners = new Map<string, Set<() => void>>();
const handles = new Map<string, ClubSocketHandle>();

function setState(clubId: string, next: ClubSocketState | undefined) {
  if (next) states.set(clubId, next);
  else states.delete(clubId);
  for (const l of stateListeners.get(clubId) ?? []) l();
}

/** The state of the club page's socket (status, opens), for features. */
export function useClubSocketState(clubId: string): ClubSocketState {
  const subscribe = useCallback(
    (onChange: () => void) => {
      let set = stateListeners.get(clubId);
      if (!set) {
        set = new Set();
        stateListeners.set(clubId, set);
      }
      set.add(onChange);
      return () => {
        set.delete(onChange);
        if (set.size === 0) stateListeners.delete(clubId);
      };
    },
    [clubId],
  );
  return useSyncExternalStore(subscribe, () => states.get(clubId) ?? NOT_OPEN);
}

/** Sends m on the club page's socket; false when it isn't open (nothing was sent). */
export function sendOnClubSocket(clubId: string, m: SocketMessage): boolean {
  return handles.get(clubId)?.send(m) ?? false;
}

/**
 * Opens the one WebSocket of the club being viewed (task 039), hands its
 * messages to every useClubSocketMessages listener and returns the connection
 * status. onEnd runs when the server refuses it for good or access is lost.
 * Features read its state with useClubSocketState and send with
 * sendOnClubSocket (task 040).
 */
export function useClubSocket(
  clubId: string,
  { onEnd }: { onEnd?: (reason: SocketEndReason) => void } = {},
): SocketStatus {
  const [status, setStatus] = useState<SocketStatus>("connecting");
  const onEndRef = useRef(onEnd);
  useEffect(() => {
    onEndRef.current = onEnd;
  }, [onEnd]);

  useEffect(() => {
    let opens = 0;
    setState(clubId, { status: "connecting", opens });
    const socket = openClubSocket({
      clubId,
      onMessage: (message) => {
        for (const l of listeners.get(clubId) ?? []) l(message);
      },
      onStatus: (s) => {
        if (s === "open") opens += 1;
        setStatus(s);
        setState(clubId, { status: s, opens });
      },
      onEnd: (reason) => onEndRef.current?.(reason),
    });
    handles.set(clubId, socket);
    return () => {
      socket.close();
      if (handles.get(clubId) === socket) handles.delete(clubId);
      setState(clubId, undefined);
    };
  }, [clubId]);
  return status;
}
