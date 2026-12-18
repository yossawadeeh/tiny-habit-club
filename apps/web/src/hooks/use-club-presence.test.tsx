// @vitest-environment jsdom
import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useClubPresence, useClubPresenceSync, type ClubPresence } from "./use-club-presence";
import { useClubSocket } from "./use-club-socket";

/** A browser WebSocket the test drives as the server; records what the page sends. */
class FakeSocket {
  static all: FakeSocket[] = [];
  onopen: (() => void) | null = null;
  onmessage: ((e: { data: string }) => void) | null = null;
  onclose: ((e: { code: number }) => void) | null = null;
  onerror: (() => void) | null = null;
  sent: { type: string }[] = [];
  constructor(readonly url: string) {
    FakeSocket.all.push(this);
  }
  send(data: string) {
    this.sent.push(JSON.parse(data) as { type: string });
  }
  closed = false;
  close() {
    this.closed = true;
  }
  open() {
    act(() => {
      this.onopen?.();
    });
  }
  say(type: string, payload: unknown) {
    act(() => {
      this.onmessage?.({ data: JSON.stringify({ type, payload }) });
    });
  }
  drop() {
    act(() => {
      this.onclose?.({ code: 1006 });
    });
  }
  syncs() {
    return this.sent.filter((m) => m.type === "presence.sync").length;
  }
}

const socket = () => {
  const s = FakeSocket.all.at(-1);
  if (!s) throw new Error("no socket");
  return s;
};

let seen: ClubPresence | undefined;

function Reader() {
  seen = useClubPresence("c");
  return <span data-testid="ready">{seen.ready ? "ready" : "waiting"}</span>;
}

function Page() {
  useClubSocket("c");
  useClubPresenceSync("c");
  return <Reader />;
}

const member = (id: string) => seen?.members.get(id);

beforeEach(() => {
  FakeSocket.all = [];
  seen = undefined;
  vi.stubGlobal("WebSocket", FakeSocket);
  vi.stubGlobal(
    "fetch",
    vi.fn(() => Promise.resolve(new Response(null, { status: 426 }))),
  );
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

describe("club presence (task 042, US-11.1)", () => {
  it("asks for a snapshot on every new connection and follows the changes after it", () => {
    render(<Page />);
    expect(screen.getByTestId("ready").textContent).toBe("waiting");
    socket().open();
    expect(socket().syncs()).toBe(1);

    socket().say("presence.snapshot", {
      members: [
        { memberId: "u1", online: true, lastSeenAt: null },
        { memberId: "u2", online: false, lastSeenAt: "2026-11-25T19:45:00+07:00" },
        { memberId: "u3", online: false, lastSeenAt: null },
      ],
    });
    expect(screen.getByTestId("ready").textContent).toBe("ready");
    expect(member("u1")).toEqual({ online: true, lastSeenAt: null });
    expect(member("u2")).toEqual({ online: false, lastSeenAt: "2026-11-25T19:45:00+07:00" });

    socket().say("presence.online", { memberId: "u2" });
    expect(member("u2")).toEqual({ online: true, lastSeenAt: null });
    socket().say("presence.offline", { memberId: "u2", lastSeenAt: "2026-11-25T20:01:00+07:00" });
    expect(member("u2")).toEqual({ online: false, lastSeenAt: "2026-11-25T20:01:00+07:00" });
  });

  it("drops a member who is no longer one (offline with no last seen, RT-W9)", () => {
    render(<Page />);
    socket().open();
    socket().say("presence.snapshot", {
      members: [{ memberId: "u2", online: true, lastSeenAt: null }],
    });
    socket().say("presence.offline", { memberId: "u2", lastSeenAt: null });
    expect(member("u2")).toBeUndefined();
  });

  it("keeps what it knew while reconnecting (no flicker), then takes the new snapshot", () => {
    vi.useFakeTimers();
    render(<Page />);
    socket().open();
    socket().say("presence.snapshot", {
      members: [{ memberId: "u2", online: true, lastSeenAt: null }],
    });
    socket().drop();
    expect(member("u2")?.online).toBe(true);
    act(() => {
      vi.advanceTimersByTime(30_000);
    });
    socket().open();
    expect(socket().syncs()).toBe(1); // the new connection asked again
    socket().say("presence.snapshot", {
      members: [{ memberId: "u2", online: false, lastSeenAt: "2026-11-25T20:01:00+07:00" }],
    });
    expect(member("u2")?.online).toBe(false);
  });

  it("ignores malformed messages", () => {
    render(<Page />);
    socket().open();
    socket().say("presence.snapshot", { members: "nope" });
    socket().say("presence.online", {});
    expect(screen.getByTestId("ready").textContent).toBe("waiting");
  });
});
