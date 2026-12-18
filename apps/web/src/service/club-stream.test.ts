import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  openClubStream,
  RESYNC_AFTER_OFFLINE_MS,
  STREAM_STALE_MS,
  type ClubStreamOptions,
  type StreamMessage,
} from "./club-stream";

interface Connection {
  url: string;
  lastEventId: string | null;
  push: (text: string) => void;
  end: () => void;
}

type Planned = number | "network-error";

/** A fake server: answers each request with the next planned status (200 = open stream). */
function fakeServer(plan: Planned[] = []) {
  const connections: Connection[] = [];
  const fetchFn = vi.fn((url: string, init?: RequestInit): Promise<Response> => {
    const next = plan.shift() ?? 200;
    if (next === "network-error") return Promise.reject(new TypeError("Failed to fetch"));
    if (next !== 200) {
      return Promise.resolve(
        new Response(JSON.stringify({ error: { code: "X" } }), { status: next }),
      );
    }
    const encoder = new TextEncoder();
    let controller!: ReadableStreamDefaultController<Uint8Array>;
    const body = new ReadableStream<Uint8Array>({
      start(c) {
        controller = c;
      },
    });
    const headers = new Headers(init?.headers);
    connections.push({
      url,
      lastEventId: headers.get("Last-Event-ID"),
      push: (text) => {
        controller.enqueue(encoder.encode(text));
      },
      end: () => {
        controller.close();
      },
    });
    return Promise.resolve(new Response(body, { status: 200 }));
  });
  return { connections, fetch: fetchFn as unknown as typeof fetch };
}

function open(server: ReturnType<typeof fakeServer>, extra: Partial<ClubStreamOptions> = {}) {
  const events: StreamMessage[] = [];
  const statuses: string[] = [];
  const onResync = vi.fn();
  const onEnd = vi.fn();
  const close = openClubStream({
    clubId: "c1",
    baseURL: "/api",
    fetch: server.fetch,
    refreshSession: () => Promise.resolve("unauthenticated" as const),
    onEvent: (e) => events.push(e),
    onStatus: (s) => statuses.push(s),
    onResync,
    onEnd,
    ...extra,
  });
  return { events, statuses, onResync, onEnd, close };
}

const flush = () => vi.advanceTimersByTimeAsync(0);

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe("club stream: live events", () => {
  it("is open once the server says ready and passes on change events", async () => {
    const server = fakeServer();
    const s = open(server);
    await flush();
    expect(server.connections[0]?.url).toBe("/api/clubs/c1/stream");
    server.connections[0]?.push("id: 3\nevent: ready\ndata: {}\n\n");
    server.connections[0]?.push('id: 4\nevent: checkin.created\ndata: {"memberId":"u2"}\n\n');
    await flush();
    expect(s.statuses).toEqual(["connecting", "open"]);
    expect(s.events).toEqual([{ id: "4", type: "checkin.created", data: { memberId: "u2" } }]);
    s.close();
  });

  it("asks for a full reload on reset and when a new connection starts, not after a resume", async () => {
    const server = fakeServer();
    const s = open(server);
    await flush();
    server.connections[0]?.push("id: 3\nevent: ready\ndata: {}\n\n");
    await flush();
    expect(s.onResync).toHaveBeenCalledTimes(1);
    server.connections[0]?.end();
    await vi.advanceTimersByTimeAsync(500);
    server.connections[1]?.push("id: 3\nevent: ready\ndata: {}\n\n");
    await flush();
    expect(s.onResync).toHaveBeenCalledTimes(1);
    server.connections[1]?.push("id: 9\nevent: reset\ndata: {}\n\n");
    await flush();
    expect(s.onResync).toHaveBeenCalledTimes(2);
    expect(s.events).toEqual([]);
    s.close();
  });
});

describe("club stream: reconnecting (US-9.1 AC5, AC6)", () => {
  it("reconnects with the last event id, waiting longer after each failure", async () => {
    const server = fakeServer([200, "network-error", 200]);
    const s = open(server);
    await flush();
    server.connections[0]?.push("id: 7\nevent: ready\ndata: {}\n\n");
    await flush();
    server.connections[0]?.end();
    await flush();
    expect(s.statuses.at(-1)).toBe("reconnecting");
    await vi.advanceTimersByTimeAsync(499);
    expect(server.fetch).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(1);
    expect(server.fetch).toHaveBeenCalledTimes(2);
    await vi.advanceTimersByTimeAsync(999);
    expect(server.fetch).toHaveBeenCalledTimes(2);
    await vi.advanceTimersByTimeAsync(1);
    expect(server.fetch).toHaveBeenCalledTimes(3);
    expect(server.connections[1]?.lastEventId).toBe("7");
    server.connections[1]?.push("id: 7\nevent: ready\ndata: {}\n\n");
    await flush();
    expect(s.statuses.at(-1)).toBe("open");
    s.close();
  });

  it("reconnects when nothing arrives for a minute (a dead connection)", async () => {
    const server = fakeServer();
    const s = open(server);
    await flush();
    server.connections[0]?.push("id: 1\nevent: ready\ndata: {}\n\n");
    await vi.advanceTimersByTimeAsync(STREAM_STALE_MS - 1000);
    server.connections[0]?.push(": heartbeat\n\n");
    await vi.advanceTimersByTimeAsync(STREAM_STALE_MS - 1000);
    expect(server.fetch).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(1000 + 500);
    expect(server.fetch).toHaveBeenCalledTimes(2);
    expect(server.connections[1]?.lastEventId).toBe("1");
    s.close();
  });

  it("reloads everything after resuming from more than 10 minutes offline (US-9.1 AC5)", async () => {
    const server = fakeServer([200, ...Array<Planned>(26).fill("network-error"), 200, 200]);
    const s = open(server);
    await flush();
    server.connections[0]?.push("id: 4\nevent: ready\ndata: {}\n\n");
    await flush();
    expect(s.onResync).toHaveBeenCalledTimes(1);
    server.connections[0]?.end();
    await vi.advanceTimersByTimeAsync(RESYNC_AFTER_OFFLINE_MS + 62_000);
    expect(server.connections).toHaveLength(2);
    server.connections[1]?.push("id: 4\nevent: ready\ndata: {}\n\n");
    await flush();
    expect(server.connections[1]?.lastEventId).toBe("4");
    expect(s.onResync).toHaveBeenCalledTimes(2);

    server.connections[1]?.end();
    await vi.advanceTimersByTimeAsync(500);
    server.connections[2]?.push("id: 4\nevent: ready\ndata: {}\n\n");
    await flush();
    expect(s.onResync).toHaveBeenCalledTimes(2);
    s.close();
  });

  it("stops reconnecting once closed", async () => {
    const server = fakeServer(["network-error"]);
    const s = open(server);
    await flush();
    s.close();
    await vi.advanceTimersByTimeAsync(60_000);
    expect(server.fetch).toHaveBeenCalledTimes(1);
  });
});

describe("club stream: refused (RT-S7, E12)", () => {
  it("refreshes an expired session and reconnects at once", async () => {
    const server = fakeServer([401, 200]);
    const refreshSession = vi.fn(() => Promise.resolve("ok" as const));
    const s = open(server, { refreshSession });
    await flush();
    expect(refreshSession).toHaveBeenCalledTimes(1);
    expect(server.fetch).toHaveBeenCalledTimes(2);
    expect(s.onEnd).not.toHaveBeenCalled();
    s.close();
  });

  it("refreshes again on a later 401 when the try after a refresh failed for another reason", async () => {
    // 401 → refresh ok → the reconnect fails without network → later 401 again
    // (the new access token expired meanwhile): that is a second refresh, not Login.
    const server = fakeServer([401, "network-error", 401, 200]);
    const refreshSession = vi.fn(() => Promise.resolve("ok" as const));
    const s = open(server, { refreshSession });
    await flush();
    expect(refreshSession).toHaveBeenCalledTimes(1);
    expect(server.fetch).toHaveBeenCalledTimes(2);
    await vi.advanceTimersByTimeAsync(500);
    expect(refreshSession).toHaveBeenCalledTimes(2);
    expect(s.onEnd).not.toHaveBeenCalled();
    expect(server.fetch).toHaveBeenCalledTimes(4);
    s.close();
  });

  it("keeps reconnecting when the refresh itself fails for another reason (offline, 5xx)", async () => {
    const server = fakeServer([401, 200]);
    const refreshSession = vi.fn(() => Promise.resolve("failed" as const));
    const s = open(server, { refreshSession });
    await flush();
    expect(s.onEnd).not.toHaveBeenCalled();
    expect(s.statuses.at(-1)).toBe("reconnecting");
    await vi.advanceTimersByTimeAsync(500);
    expect(server.fetch).toHaveBeenCalledTimes(2);
    s.close();
  });

  it("does nothing more when closed while the session is being refreshed", async () => {
    const server = fakeServer([401]);
    let finish!: (r: "unauthenticated") => void;
    const refreshSession = () =>
      new Promise<"unauthenticated">((resolve) => {
        finish = resolve;
      });
    const s = open(server, { refreshSession });
    await flush();
    s.close();
    finish("unauthenticated");
    await vi.advanceTimersByTimeAsync(60_000);
    expect(s.onEnd).not.toHaveBeenCalled();
    expect(server.fetch).toHaveBeenCalledTimes(1);
  });

  it("ends without retrying when the session can't be refreshed", async () => {
    const server = fakeServer([401]);
    const s = open(server);
    await vi.advanceTimersByTimeAsync(60_000);
    expect(s.onEnd).toHaveBeenCalledWith("unauthenticated");
    expect(server.fetch).toHaveBeenCalledTimes(1);
    expect(s.statuses.at(-1)).toBe("ended");
  });

  it.each([
    [404, "not-found"],
    [403, "forbidden"],
  ])("ends without retrying on %i", async (status, reason) => {
    const server = fakeServer([status]);
    const s = open(server);
    await vi.advanceTimersByTimeAsync(60_000);
    expect(s.onEnd).toHaveBeenCalledWith(reason);
    expect(server.fetch).toHaveBeenCalledTimes(1);
  });
});

describe("club stream: access lost (US-5.1 AC3, US-5.3 AC3, task 049)", () => {
  it.each([
    ["access.revoked", '{"reason":"removed"}', "revoked"],
    ["club.deleted", "{}", "club-deleted"],
  ])("ends for good on %s without passing it on or reconnecting", async (event, data, reason) => {
    const server = fakeServer();
    const s = open(server);
    await flush();
    server.connections[0]?.push("id: 3\nevent: ready\ndata: {}\n\n");
    server.connections[0]?.push(`id: 3\nevent: ${event}\ndata: ${data}\n\n`);
    await flush();
    expect(s.onEnd).toHaveBeenCalledWith(reason);
    expect(s.statuses.at(-1)).toBe("ended");
    expect(s.events).toEqual([]);
    // The client stopped reading (the server closes its end too) and never reconnects.
    await vi.advanceTimersByTimeAsync(60_000);
    expect(server.fetch).toHaveBeenCalledTimes(1);
    expect(s.onEnd).toHaveBeenCalledTimes(1);
  });
});

describe("club stream: event names", () => {
  it.each(["constructor", "toString", "__proto__", "hasOwnProperty"])(
    "passes on an event named %s instead of ending",
    async (name) => {
      const server = fakeServer();
      const s = open(server);
      await flush();
      server.connections[0]?.push(
        `id: 3\nevent: ready\ndata: {}\n\nid: 4\nevent: ${name}\ndata: {}\n\n`,
      );
      await flush();
      expect(s.onEnd).not.toHaveBeenCalled();
      expect(s.events).toEqual([{ id: "4", type: name, data: {} }]);
      s.close();
    },
  );
});
