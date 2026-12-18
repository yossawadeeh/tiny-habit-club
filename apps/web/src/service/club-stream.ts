import { apiBaseURL, refreshSessionResult, type RefreshResult } from "./api";
import { createSseParser, type SseMessage } from "./sse";

/** A change in the club (checkin.created, checkin.updated, checkin.deleted, …). */
export interface StreamMessage {
  id: string | null;
  type: string;
  data: unknown;
}

export type StreamStatus = "connecting" | "open" | "reconnecting" | "ended";

/**
 * Why the stream stopped for good: not-found = not a member (or no such club),
 * forbidden = must set a new password first, unauthenticated = session dead,
 * revoked = I left (maybe in another tab) or was removed while it was open
 * (access.revoked), club-deleted = the owner deleted the club (club.deleted).
 */
export type StreamEndReason =
  "not-found" | "forbidden" | "unauthenticated" | "revoked" | "club-deleted";

/** Events after which the server closes the stream: access is gone (task 049). */
const ACCESS_LOST = new Map<string, StreamEndReason>([
  ["access.revoked", "revoked"],
  ["club.deleted", "club-deleted"],
]);

export interface ClubStreamOptions {
  clubId: string;
  onEvent: (message: StreamMessage) => void;
  /** Reload all of the club's data: after reset, or when a connection starts fresh. */
  onResync: () => void;
  onStatus: (status: StreamStatus) => void;
  onEnd: (reason: StreamEndReason) => void;
  fetch?: typeof fetch;
  refreshSession?: () => Promise<RefreshResult>;
  /** Current time in ms (Date.now by default). */
  now?: () => number;
  baseURL?: string;
}

/** The server sends a heartbeat every 25 s: this long without a byte means the connection is dead. */
export const STREAM_STALE_MS = 60_000;

/**
 * Offline longer than this, the page reloads everything even when the server
 * could replay what was missed (US-9.1 AC5: "หลุดเกิน 10 นาที").
 */
export const RESYNC_AFTER_OFFLINE_MS = 10 * 60_000;

/** Wait before reconnect attempt n (0-based): 0.5 s, 1 s, 2 s, … up to 30 s (NFR Resilience). */
export function reconnectDelay(failures: number): number {
  return Math.min(30_000, 500 * 2 ** failures);
}

/**
 * Opens the club's SSE stream (GET /api/clubs/:id/stream) with fetch rather
 * than EventSource, so 401 (refresh, then resume — RT-S7) and 404 (not a
 * member) can be told apart from a dropped connection. Reconnects on its own,
 * resuming with Last-Event-ID so nothing is missed or repeated (US-9.1 AC5).
 * Returns close().
 */
export function openClubStream(o: ClubStreamOptions): () => void {
  const fetchFn = o.fetch ?? ((input, init) => fetch(input, init));
  const refresh = o.refreshSession ?? refreshSessionResult;
  const now = o.now ?? (() => Date.now());
  // When the last byte arrived: how long the client was offline before a resume.
  let lastByteAt = now();
  const url = `${o.baseURL ?? apiBaseURL}/clubs/${encodeURIComponent(o.clubId)}/stream`;
  // Read through isClosed(): it changes while connect() awaits.
  const state = { closed: false };
  const isClosed = () => state.closed;
  let lastEventId: string | null = null;
  let failures = 0;
  // A refresh was just made: another 401 before the stream opens means the session is dead.
  let refreshed = false;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;
  let staleTimer: ReturnType<typeof setTimeout> | undefined;
  let abort: AbortController | null = null;
  let reader: ReadableStreamDefaultReader<Uint8Array> | null = null;

  const stopReading = () => {
    clearTimeout(staleTimer);
    abort?.abort();
    void reader?.cancel().catch(() => undefined);
  };

  const end = (reason: StreamEndReason) => {
    state.closed = true;
    o.onStatus("ended");
    o.onEnd(reason);
  };

  const scheduleReconnect = () => {
    if (state.closed) return;
    // The last try failed for another reason than 401: a later 401 (say the
    // new access token expired meanwhile) deserves a refresh of its own.
    refreshed = false;
    o.onStatus("reconnecting");
    retryTimer = setTimeout(() => {
      retryTimer = undefined;
      void connect();
    }, reconnectDelay(failures));
    failures += 1;
  };

  const handle = (m: SseMessage, resumedFrom: string | null, offlineMs: number) => {
    if (state.closed) return;
    if (m.id !== null) lastEventId = m.id;
    const lost = ACCESS_LOST.get(m.event);
    if (lost) {
      // No reconnect: it would only get 404.
      end(lost);
      stopReading();
    } else if (m.event === "ready") {
      failures = 0;
      refreshed = false;
      o.onStatus("open");
      if (resumedFrom === null || offlineMs > RESYNC_AFTER_OFFLINE_MS) o.onResync();
    } else if (m.event === "reset") {
      o.onResync();
    } else {
      o.onEvent({ id: m.id, type: m.event, data: parseData(m.data) });
    }
  };

  const armStale = () => {
    clearTimeout(staleTimer);
    staleTimer = setTimeout(stopReading, STREAM_STALE_MS);
  };

  async function connect(): Promise<void> {
    if (state.closed) return;
    const resumedFrom = lastEventId;
    abort = new AbortController();
    try {
      const headers: Record<string, string> = { Accept: "text/event-stream" };
      if (resumedFrom !== null) headers["Last-Event-ID"] = resumedFrom;
      const res = await fetchFn(url, {
        credentials: "include",
        cache: "no-store",
        headers,
        signal: abort.signal,
      });
      if (isClosed()) {
        void res.body?.cancel();
        return;
      }
      if (res.status === 401) {
        const result = refreshed ? "unauthenticated" : await refresh();
        if (isClosed()) return;
        if (result === "ok") {
          refreshed = true;
          void connect();
          return;
        }
        // Only a 401 from the refresh itself means the session is dead; a
        // network error or 5xx is tried again like a dropped connection.
        if (result === "unauthenticated") {
          end("unauthenticated");
          return;
        }
        throw new Error("session refresh failed");
      }
      if (res.status === 404) {
        end("not-found");
        return;
      }
      if (res.status === 403) {
        end("forbidden");
        return;
      }
      if (!res.ok || !res.body) throw new Error(`stream answered ${String(res.status)}`);
      reader = res.body.getReader();
      const parse = createSseParser();
      const decoder = new TextDecoder();
      armStale();
      for (;;) {
        const { done, value } = await reader.read();
        if (done || isClosed()) break;
        armStale();
        const offlineMs = now() - lastByteAt;
        lastByteAt = now();
        for (const m of parse(decoder.decode(value, { stream: true }))) {
          handle(m, resumedFrom, offlineMs);
        }
      }
    } catch {
      // Network error or aborted: reconnect below.
    } finally {
      clearTimeout(staleTimer);
      reader = null;
    }
    scheduleReconnect();
  }

  o.onStatus("connecting");
  void connect();
  const onOnline = () => {
    // Back online: try now instead of waiting out the backoff.
    if (retryTimer === undefined || state.closed) return;
    clearTimeout(retryTimer);
    retryTimer = undefined;
    void connect();
  };
  const win = typeof window === "undefined" ? undefined : window;
  win?.addEventListener("online", onOnline);

  return () => {
    state.closed = true;
    clearTimeout(retryTimer);
    win?.removeEventListener("online", onOnline);
    stopReading();
  };
}

function parseData(data: string): unknown {
  try {
    return JSON.parse(data) as unknown;
  } catch {
    return data;
  }
}
