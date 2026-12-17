import { useEffect, useRef, useState } from "react";
import {
  openClubStream,
  type StreamEndReason,
  type StreamMessage,
  type StreamStatus,
} from "@/service/club-stream";

/** What a feature hears from the club's stream: a change, or "reload everything". */
export type ClubStreamSignal = { kind: "event"; message: StreamMessage } | { kind: "resync" };
export type ClubStreamListener = (signal: ClubStreamSignal) => void;

// Listeners per club. Features subscribe here, so none imports another (no cross-feature imports).
const listeners = new Map<string, Set<ClubStreamListener>>();

/**
 * Lets a feature react to the club page's stream, e.g. invalidate its queries.
 * Events only say what changed: data always comes from the API. Pass a stable
 * listener (useCallback).
 */
export function useClubStreamEvents(clubId: string, listener: ClubStreamListener): void {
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
 * Opens the one stream of the club being viewed (RT-S1), hands its events to
 * every useClubStreamEvents listener and returns the connection status (for
 * the reconnect banner). onEnd runs when the server refuses it for good.
 */
export function useClubStream(
  clubId: string,
  { onEnd }: { onEnd?: (reason: StreamEndReason) => void } = {},
): StreamStatus {
  const [status, setStatus] = useState<StreamStatus>("connecting");
  const onEndRef = useRef(onEnd);
  useEffect(() => {
    onEndRef.current = onEnd;
  }, [onEnd]);

  useEffect(() => {
    const dispatch = (signal: ClubStreamSignal) => {
      for (const l of listeners.get(clubId) ?? []) l(signal);
    };
    return openClubStream({
      clubId,
      onEvent: (message) => {
        dispatch({ kind: "event", message });
      },
      onResync: () => {
        dispatch({ kind: "resync" });
      },
      onStatus: setStatus,
      onEnd: (reason) => onEndRef.current?.(reason),
    });
  }, [clubId]);
  return status;
}
