import { useEffect, useRef, useState } from "react";
import {
  openClubSocket,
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
 * Opens the one WebSocket of the club being viewed (task 039), hands its
 * messages to every useClubSocketMessages listener and returns the connection
 * status. onEnd runs when the server refuses it for good or access is lost.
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
    const socket = openClubSocket({
      clubId,
      onMessage: (message) => {
        for (const l of listeners.get(clubId) ?? []) l(message);
      },
      onStatus: setStatus,
      onEnd: (reason) => onEndRef.current?.(reason),
    });
    return socket.close;
  }, [clubId]);
  return status;
}
