import { apiBaseURL, refreshSessionResult, type RefreshResult } from "./api";
import { reconnectDelay, type StreamEndReason, type StreamStatus } from "./club-stream";

/** Every message on the club's WebSocket, both ways (ADR 0005). */
export interface SocketMessage {
  type: string;
  /** Made by the client on its messages (RT-W3); replies carry it back. */
  id?: string;
  payload?: unknown;
}

export type SocketStatus = StreamStatus;
/** Why the socket stopped for good: the same reasons as the club's stream. */
export type SocketEndReason = StreamEndReason;

/** The client pings this often (the browser can't see the server's pings, RT-W7). */
export const SOCKET_PING_MS = 20_000;
/** No reply this long after the last sign of life (a ping unanswered for 10 s): the connection is dead (RT-W7). */
export const SOCKET_DEAD_MS = 30_000;

/** Messages after which the server closes the socket: access is gone (RT-W9). */
const ACCESS_LOST = new Map<string, SocketEndReason>([
  ["access.revoked", "revoked"],
  ["club.deleted", "club-deleted"],
]);

/** Close codes the server ends with on purpose (see the API docs of /ws). */
const CLOSE_SESSION = 4401;
const CLOSE_PASSWORD_CHANGE = 4403;
const CLOSE_GONE = 4404;

export interface ClubSocketOptions {
  clubId: string;
  onMessage: (message: SocketMessage) => void;
  onStatus: (status: SocketStatus) => void;
  onEnd: (reason: SocketEndReason) => void;
  WebSocket?: typeof WebSocket;
  fetch?: typeof fetch;
  refreshSession?: () => Promise<RefreshResult>;
  baseURL?: string;
  /** The page's URL, to resolve a relative API base (window.location.href by default). */
  href?: string;
}

export interface ClubSocketHandle {
  /** Sends m if the socket is open; false otherwise. */
  send: (m: SocketMessage) => boolean;
  close: () => void;
}

/** ws(s)://… of GET {base}/clubs/:id/ws, on the page's host when the base is relative. */
export function clubSocketURL(base: string, clubId: string, href: string): string {
  const url = new URL(`${base}/clubs/${encodeURIComponent(clubId)}/ws`, href);
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  return url.toString();
}

/**
 * Opens the club's WebSocket (task 039) and keeps it open: reconnects with
 * growing waits, pings the server and drops it when silent for 30 s (RT-W7).
 * A browser can't read why an upgrade was refused, so a connection that
 * closes before opening asks with a plain GET of the same URL: 401 →
 * refresh the session and reconnect, else Login (RT-W10, E7); 404 / 403 →
 * stop. Close codes 4401 / 4404 / 4403 mean the same once open.
 * access.revoked / club.deleted end it for good (RT-W9).
 */
export function openClubSocket(o: ClubSocketOptions): ClubSocketHandle {
  const Socket = o.WebSocket ?? WebSocket;
  const fetchFn = o.fetch ?? ((input, init) => fetch(input, init));
  const refresh = o.refreshSession ?? refreshSessionResult;
  const base = o.baseURL ?? apiBaseURL;
  const probeURL = `${base}/clubs/${encodeURIComponent(o.clubId)}/ws`;
  const url = clubSocketURL(base, o.clubId, o.href ?? window.location.href);
  // Read through isClosed(): it changes while a probe or refresh is awaited.
  const state = { closed: false };
  const isClosed = () => state.closed;
  let ws: WebSocket | null = null;
  let isOpen = false;
  let failures = 0;
  // A refresh was just made: another 401 before opening means the session is dead.
  let refreshed = false;
  let pings = 0;
  let retryTimer: ReturnType<typeof setTimeout> | undefined;
  let pingTimer: ReturnType<typeof setInterval> | undefined;
  let deadTimer: ReturnType<typeof setTimeout> | undefined;

  const stopTimers = () => {
    clearInterval(pingTimer);
    clearTimeout(deadTimer);
  };

  /** Forgets the current socket (its late events are ignored) and closes it. */
  const drop = () => {
    stopTimers();
    const old = ws;
    ws = null;
    isOpen = false;
    if (!old) return;
    old.onopen = old.onmessage = old.onclose = old.onerror = null;
    old.close();
  };

  const end = (reason: SocketEndReason) => {
    state.closed = true;
    drop();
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
      connect();
    }, reconnectDelay(failures));
    failures += 1;
  };

  // Armed when a ping goes out, cleared by anything the server sends: a
  // hidden tab's throttled timers then can't drop a live connection (the
  // reply arrives as a network event, which isn't throttled).
  const armDead = () => {
    clearTimeout(deadTimer);
    deadTimer = setTimeout(() => {
      drop();
      scheduleReconnect();
    }, SOCKET_DEAD_MS - SOCKET_PING_MS);
  };

  const send = (m: SocketMessage): boolean => {
    if (!ws || !isOpen) return false;
    ws.send(JSON.stringify(m));
    return true;
  };

  /** 401: refresh the session, then reconnect at once; Login if it is dead. */
  const afterUnauthorized = async () => {
    const result = refreshed ? "unauthenticated" : await refresh();
    if (isClosed()) return;
    if (result === "ok") {
      refreshed = true;
      connect();
    } else if (result === "unauthenticated") end("unauthenticated");
    else scheduleReconnect();
  };

  /** Why was the upgrade refused? A plain GET gets the same checks as JSON. */
  const probe = async () => {
    let status = 0;
    try {
      const res = await fetchFn(probeURL, { credentials: "include", cache: "no-store" });
      status = res.status;
      void res.body?.cancel();
    } catch {
      // No network: like a dropped connection.
    }
    if (isClosed()) return;
    if (status === 401) await afterUnauthorized();
    else if (status === 404) end("not-found");
    else if (status === 403) end("forbidden");
    else scheduleReconnect();
  };

  const onClose = (code: number, wasOpen: boolean) => {
    drop();
    if (state.closed) return;
    if (!wasOpen) {
      void probe();
      return;
    }
    if (code === CLOSE_SESSION) void afterUnauthorized();
    else if (code === CLOSE_GONE) end("not-found");
    else if (code === CLOSE_PASSWORD_CHANGE) end("forbidden");
    else scheduleReconnect();
  };

  function connect(): void {
    if (state.closed) return;
    const socket = new Socket(url);
    ws = socket;
    socket.onopen = () => {
      isOpen = true;
      failures = 0;
      refreshed = false;
      o.onStatus("open");
      pingTimer = setInterval(() => {
        pings += 1;
        if (send({ type: "ping", id: `p${String(pings)}` })) armDead();
      }, SOCKET_PING_MS);
    };
    socket.onmessage = (e: MessageEvent) => {
      clearTimeout(deadTimer);
      const m = parse(e.data);
      if (!m || m.type === "pong") return;
      const lost = ACCESS_LOST.get(m.type);
      if (lost) {
        end(lost); // no reconnect: it would only get 404
        return;
      }
      o.onMessage(m);
    };
    socket.onclose = (e: CloseEvent) => {
      onClose(e.code, isOpen);
    };
  }

  o.onStatus("connecting");
  connect();
  const onOnline = () => {
    // Back online: try now instead of waiting out the backoff.
    if (retryTimer === undefined || state.closed) return;
    clearTimeout(retryTimer);
    retryTimer = undefined;
    connect();
  };
  const win = typeof window === "undefined" ? undefined : window;
  win?.addEventListener("online", onOnline);

  return {
    send,
    close: () => {
      state.closed = true;
      clearTimeout(retryTimer);
      win?.removeEventListener("online", onOnline);
      drop();
    },
  };
}

function parse(data: unknown): SocketMessage | null {
  if (typeof data !== "string") return null;
  try {
    const m = JSON.parse(data) as unknown;
    if (typeof m !== "object" || m === null || !("type" in m) || typeof m.type !== "string") {
      return null;
    }
    return m as SocketMessage;
  } catch {
    return null;
  }
}
