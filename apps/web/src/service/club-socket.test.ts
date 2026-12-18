// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { RefreshResult } from "./api";
import {
  clubSocketURL,
  openClubSocket,
  SOCKET_DEAD_MS,
  SOCKET_PING_MS,
  type ClubSocketOptions,
  type SocketMessage,
} from "./club-socket";

/** A browser WebSocket the test drives as the server. */
class FakeSocket {
  static all: FakeSocket[] = [];
  onopen: ((e: Event) => void) | null = null;
  onmessage: ((e: MessageEvent) => void) | null = null;
  onclose: ((e: CloseEvent) => void) | null = null;
  onerror: ((e: Event) => void) | null = null;
  sent: SocketMessage[] = [];
  closedWith: number | null = null;

  constructor(readonly url: string) {
    FakeSocket.all.push(this);
  }

  send(data: string) {
    this.sent.push(JSON.parse(data) as SocketMessage);
  }

  close(code = 1000) {
    this.closedWith = code;
  }

  // --- the server's side ---
  accept() {
    this.onopen?.(new Event("open"));
  }

  say(m: SocketMessage) {
    this.onmessage?.({ data: JSON.stringify(m) } as MessageEvent);
  }

  /** The connection closed: before onopen this is a refused upgrade (browsers say 1006). */
  end(code = 1006) {
    this.onclose?.({ code } as CloseEvent);
  }
}

function latest(): FakeSocket {
  const s = FakeSocket.all.at(-1);
  if (!s) throw new Error("no socket");
  return s;
}

/** The probe (plain GET of the same URL) answers with these statuses, in order. */
function prober(statuses: (number | "network-error")[] = []) {
  const urls: string[] = [];
  const fetchFn = vi.fn((url: string) => {
    urls.push(url);
    const next = statuses.shift() ?? 426;
    if (next === "network-error") return Promise.reject(new TypeError("Failed to fetch"));
    return Promise.resolve(new Response("{}", { status: next }));
  });
  return { urls, fetch: fetchFn as unknown as typeof fetch };
}

function open(extra: Partial<ClubSocketOptions> = {}) {
  const messages: SocketMessage[] = [];
  const statuses: string[] = [];
  const onEnd = vi.fn();
  const probe = prober();
  const handle = openClubSocket({
    clubId: "c1",
    baseURL: "/api",
    href: "http://localhost:5173/clubs/c1",
    WebSocket: FakeSocket as unknown as typeof WebSocket,
    fetch: probe.fetch,
    refreshSession: () => Promise.resolve<RefreshResult>("unauthenticated"),
    onMessage: (m) => messages.push(m),
    onStatus: (s) => statuses.push(s),
    onEnd,
    ...extra,
  });
  return { messages, statuses, onEnd, handle, probe };
}

const flush = () => vi.advanceTimersByTimeAsync(0);

beforeEach(() => {
  vi.useFakeTimers();
  FakeSocket.all = [];
});

afterEach(() => {
  vi.useRealTimers();
});

describe("clubSocketURL", () => {
  it("turns the API base into a ws(s) URL on the page's host", () => {
    expect(clubSocketURL("/api", "c 1", "http://localhost:5173/clubs/x")).toBe(
      "ws://localhost:5173/api/clubs/c%201/ws",
    );
    expect(clubSocketURL("/api", "c1", "https://app.example/clubs/x")).toBe(
      "wss://app.example/api/clubs/c1/ws",
    );
    expect(clubSocketURL("https://api.example/api", "c1", "https://app.example/")).toBe(
      "wss://api.example/api/clubs/c1/ws",
    );
  });
});

describe("openClubSocket: reconnecting (NFR Resilience)", () => {
  it("connects, says open, and hands over messages other than pong", async () => {
    const s = open();
    expect(s.statuses).toEqual(["connecting"]);
    expect(latest().url).toBe("ws://localhost:5173/api/clubs/c1/ws");
    latest().accept();
    latest().say({ type: "pong", id: "p1" });
    latest().say({ type: "chat.message", id: "m1", payload: { text: "hi" } });
    await flush();
    expect(s.statuses).toEqual(["connecting", "open"]);
    expect(s.messages).toEqual([{ type: "chat.message", id: "m1", payload: { text: "hi" } }]);
  });

  it("waits longer after each failed try (0.5 s, 1 s, 2 s) and starts over once open", async () => {
    const s = open();
    latest().end(); // refused; the probe says 426: a dropped connection, not a refusal
    await flush();
    expect(s.statuses.at(-1)).toBe("reconnecting");
    expect(s.probe.urls).toEqual(["/api/clubs/c1/ws"]);
    await vi.advanceTimersByTimeAsync(499);
    expect(FakeSocket.all).toHaveLength(1);
    await vi.advanceTimersByTimeAsync(1);
    expect(FakeSocket.all).toHaveLength(2);

    latest().end();
    await vi.advanceTimersByTimeAsync(999);
    expect(FakeSocket.all).toHaveLength(2);
    await vi.advanceTimersByTimeAsync(1);
    expect(FakeSocket.all).toHaveLength(3);

    latest().end();
    await vi.advanceTimersByTimeAsync(2000);
    expect(FakeSocket.all).toHaveLength(4);

    latest().accept();
    latest().end(1006); // dropped after being open: no probe, back to 0.5 s
    await flush();
    expect(s.probe.urls).toHaveLength(3);
    await vi.advanceTimersByTimeAsync(500);
    expect(FakeSocket.all).toHaveLength(5);
    expect(s.onEnd).not.toHaveBeenCalled();
  });

  it("reconnects when the server goes away (1001) or the probe has no network", async () => {
    const probe = prober(["network-error"]);
    const s = open({ fetch: probe.fetch });
    latest().end();
    await vi.advanceTimersByTimeAsync(500);
    expect(FakeSocket.all).toHaveLength(2);
    latest().accept();
    latest().end(1001);
    await vi.advanceTimersByTimeAsync(500);
    expect(FakeSocket.all).toHaveLength(3);
    expect(s.onEnd).not.toHaveBeenCalled();
  });

  it("tries again at once when the browser comes back online", async () => {
    open();
    latest().end();
    await flush();
    window.dispatchEvent(new Event("online"));
    await flush();
    expect(FakeSocket.all).toHaveLength(2);
  });

  it("close() stops everything: no reconnect, socket closed, nothing handed over", async () => {
    const s = open();
    const first = latest();
    first.accept();
    s.handle.close();
    expect(first.closedWith).toBe(1000);
    first.say({ type: "chat.message" });
    first.end(1001);
    await vi.advanceTimersByTimeAsync(60_000);
    expect(FakeSocket.all).toHaveLength(1);
    expect(s.messages).toEqual([]);
    expect(s.onEnd).not.toHaveBeenCalled();
  });
});

describe("openClubSocket: heartbeat (RT-W7)", () => {
  it("pings every 20 s; answers keep it open", async () => {
    open();
    const socket = latest();
    socket.accept();
    for (let i = 1; i <= 3; i++) {
      await vi.advanceTimersByTimeAsync(SOCKET_PING_MS);
      const ping = socket.sent.at(-1);
      expect(ping?.type).toBe("ping");
      socket.say({ type: "pong", id: ping?.id });
    }
    expect(socket.sent.map((m) => m.id)).toEqual(["p1", "p2", "p3"]);
    expect(FakeSocket.all).toHaveLength(1);
    expect(socket.closedWith).toBeNull();
  });

  it("drops a server that doesn't answer a ping within 10 s (30 s after it last spoke) and reconnects", async () => {
    const s = open();
    const socket = latest();
    socket.accept();
    await vi.advanceTimersByTimeAsync(SOCKET_DEAD_MS - 1);
    expect(socket.closedWith).toBeNull();
    await vi.advanceTimersByTimeAsync(1);
    expect(socket.closedWith).not.toBeNull();
    expect(s.statuses.at(-1)).toBe("reconnecting");
    socket.end(1006); // the late close event of the dropped socket changes nothing
    await vi.advanceTimersByTimeAsync(500);
    expect(FakeSocket.all).toHaveLength(2);
    expect(s.probe.urls).toEqual([]);
  });
});

describe("openClubSocket: refused or closed by the server", () => {
  it("refused with 401: refreshes the session and reconnects at once (RT-W10)", async () => {
    const probe = prober([401]);
    const refreshSession = vi.fn(() => Promise.resolve<RefreshResult>("ok"));
    const s = open({ fetch: probe.fetch, refreshSession });
    latest().end();
    await flush();
    expect(refreshSession).toHaveBeenCalledTimes(1);
    expect(FakeSocket.all).toHaveLength(2);
    latest().accept();
    expect(s.statuses.at(-1)).toBe("open");
  });

  it("closed with 4401 while open (expired, revoked): refreshes and reconnects (RT-W10)", async () => {
    const refreshSession = vi.fn(() => Promise.resolve<RefreshResult>("ok"));
    open({ refreshSession });
    latest().accept();
    latest().end(4401);
    await flush();
    expect(refreshSession).toHaveBeenCalledTimes(1);
    expect(FakeSocket.all).toHaveLength(2);
  });

  it("goes to Login when the refresh says the session is dead (E7)", async () => {
    const s = open(); // refresh answers unauthenticated
    latest().accept();
    latest().end(4401);
    await flush();
    expect(s.onEnd).toHaveBeenCalledWith("unauthenticated");
    expect(s.statuses.at(-1)).toBe("ended");
    await vi.advanceTimersByTimeAsync(60_000);
    expect(FakeSocket.all).toHaveLength(1);
  });

  it("gives up when still refused with 401 right after a refresh", async () => {
    const probe = prober([401, 401]);
    const refreshSession = vi.fn(() => Promise.resolve<RefreshResult>("ok"));
    const s = open({ fetch: probe.fetch, refreshSession });
    latest().end();
    await flush();
    latest().end();
    await flush();
    expect(refreshSession).toHaveBeenCalledTimes(1);
    expect(s.onEnd).toHaveBeenCalledWith("unauthenticated");
  });

  it("refreshes again on a later 401 when the try after a refresh failed for another reason", async () => {
    // 401 → refresh ok → the reconnect fails without network → later 401 again
    // (the new access token expired meanwhile): that is a second refresh, not Login.
    const probe = prober([401, "network-error", 401]);
    const refreshSession = vi.fn(() => Promise.resolve<RefreshResult>("ok"));
    const s = open({ fetch: probe.fetch, refreshSession });
    latest().end();
    await flush();
    expect(refreshSession).toHaveBeenCalledTimes(1);
    expect(FakeSocket.all).toHaveLength(2);
    latest().end();
    await vi.advanceTimersByTimeAsync(500);
    expect(FakeSocket.all).toHaveLength(3);
    latest().end();
    await flush();
    expect(refreshSession).toHaveBeenCalledTimes(2);
    expect(s.onEnd).not.toHaveBeenCalled();
    expect(FakeSocket.all).toHaveLength(4);
  });

  it("tries again later when the refresh itself fails (network, 5xx)", async () => {
    const refreshSession = vi.fn(() => Promise.resolve<RefreshResult>("failed"));
    const s = open({ refreshSession });
    latest().accept();
    latest().end(4401);
    await flush();
    expect(s.onEnd).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(500);
    expect(FakeSocket.all).toHaveLength(2);
  });

  it.each([
    [404, "not-found"],
    [403, "forbidden"],
  ] as const)("refused with %i: ends with %s and doesn't reconnect", async (status, reason) => {
    const probe = prober([status]);
    const s = open({ fetch: probe.fetch });
    latest().end();
    await flush();
    expect(s.onEnd).toHaveBeenCalledWith(reason);
    await vi.advanceTimersByTimeAsync(60_000);
    expect(FakeSocket.all).toHaveLength(1);
  });

  it.each([
    [4404, "not-found"],
    [4403, "forbidden"],
  ] as const)("closed with %i while open: ends with %s", async (code, reason) => {
    const s = open();
    latest().accept();
    latest().end(code);
    await flush();
    expect(s.onEnd).toHaveBeenCalledWith(reason);
    await vi.advanceTimersByTimeAsync(60_000);
    expect(FakeSocket.all).toHaveLength(1);
  });

  it.each([
    ["access.revoked", { reason: "removed" }, "revoked"],
    ["club.deleted", {}, "club-deleted"],
  ] as const)(
    "%s: ends with %s once, closes, never reconnects (RT-W9)",
    async (type, payload, reason) => {
      const s = open();
      const socket = latest();
      socket.accept();
      socket.say({ type, payload });
      socket.end(4404);
      await vi.advanceTimersByTimeAsync(60_000);
      expect(s.onEnd).toHaveBeenCalledTimes(1);
      expect(s.onEnd).toHaveBeenCalledWith(reason);
      expect(socket.closedWith).not.toBeNull();
      expect(FakeSocket.all).toHaveLength(1);
      expect(s.messages).toEqual([]);
    },
  );

  it("a close() while the refresh is in flight does nothing more", async () => {
    let resolve!: (r: RefreshResult) => void;
    const refreshSession = vi.fn(
      () =>
        new Promise<RefreshResult>((r) => {
          resolve = r;
        }),
    );
    const s = open({ refreshSession });
    latest().accept();
    latest().end(4401);
    await flush();
    s.handle.close();
    resolve("unauthenticated");
    await vi.advanceTimersByTimeAsync(60_000);
    expect(s.onEnd).not.toHaveBeenCalled();
    expect(FakeSocket.all).toHaveLength(1);
  });
});

describe("openClubSocket: send", () => {
  it("sends only while open", () => {
    const s = open();
    expect(s.handle.send({ type: "x" })).toBe(false);
    latest().accept();
    expect(s.handle.send({ type: "x", id: "1" })).toBe(true);
    expect(latest().sent).toEqual([{ type: "x", id: "1" }]);
  });
});
