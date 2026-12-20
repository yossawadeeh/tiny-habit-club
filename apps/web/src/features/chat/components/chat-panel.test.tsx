// @vitest-environment jsdom
import { act, cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { StrictMode } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useClubPresenceSync } from "@/hooks/use-club-presence";
import { useClubSocket } from "@/hooks/use-club-socket";
import { api } from "@/service/api";
import { renderWithProviders } from "@/test-utils";
import type { ChatMessage, ChatPage } from "../api/chat-api";
import { CHAT_ACK_TIMEOUT_MS } from "../api/use-chat-room";
import {
  TYPING_AFTER_MESSAGE_MS,
  TYPING_EXPIRE_MS,
  TYPING_SEND_MS,
} from "../hooks/use-chat-typing";
import { ChatPanel } from "./chat-panel";

const ME = "u1";

function msg(seq: number, over: Partial<ChatMessage> = {}): ChatMessage {
  return {
    seq,
    clientMsgId: `c-${String(seq)}`,
    body: `ข้อความ ${String(seq)}`,
    sentAt: "2026-11-25T07:03:00+07:00",
    sender: { id: "u2", displayName: "ต้น", avatarUrl: null, hasLeft: false },
    ...over,
  };
}

/** A browser WebSocket the test drives as the server; records what the page sends. */
class FakeSocket {
  static all: FakeSocket[] = [];
  onopen: (() => void) | null = null;
  onmessage: ((e: { data: string }) => void) | null = null;
  onclose: ((e: { code: number }) => void) | null = null;
  onerror: (() => void) | null = null;
  sent: { type: string; id?: string; payload?: Record<string, unknown> }[] = [];
  closed = false;
  constructor(readonly url: string) {
    FakeSocket.all.push(this);
  }
  send(data: string) {
    this.sent.push(JSON.parse(data) as FakeSocket["sent"][number]);
  }
  close() {
    this.closed = true;
  }
  open() {
    act(() => {
      this.onopen?.();
    });
  }
  say(m: unknown) {
    act(() => {
      this.onmessage?.({ data: JSON.stringify(m) });
    });
  }
  drop() {
    act(() => {
      this.onclose?.({ code: 1006 });
    });
  }
  of(type: string) {
    return this.sent.filter((m) => m.type === type);
  }
}

const socket = () => {
  const s = FakeSocket.all.at(-1);
  if (!s) throw new Error("no socket");
  return s;
};

const original = api.defaults.adapter;
type Adapter = Extract<NonNullable<typeof original>, (...args: never[]) => unknown>;

/** Answers the history (by before=) and today; records the history requests. */
function fakeApi(pages: Record<string, ChatPage | (() => ChatPage)>) {
  const calls: string[] = [];
  const adapter: Adapter = (config) => {
    const before = (config.params as { before?: string } | undefined)?.before ?? "";
    let item: unknown;
    if (config.url === "/today") item = { today: "2026-11-25" };
    else if (config.url === "/clubs/c/messages") {
      calls.push(before);
      const p = pages[before];
      item = typeof p === "function" ? p() : p;
    }
    if (item === undefined) return Promise.reject(new Error(`unexpected ${config.url ?? ""}`));
    return Promise.resolve({
      data: { data: { item } },
      status: 200,
      statusText: "OK",
      headers: {},
      config,
    });
  };
  api.defaults.adapter = adapter;
  return calls;
}

function Harness() {
  useClubSocket("c");
  return <ChatPanel clubId="c" inviteLink="https://x/join/t" meId={ME} />;
}

function PopupHarness({ onClose }: { onClose?: () => void }) {
  useClubSocket("c");
  return <ChatPanel clubId="c" inviteLink="https://x/join/t" meId={ME} onClose={onClose} />;
}

function UnreadHarness({ onUnread }: { onUnread: (count: number, more: boolean) => void }) {
  useClubSocket("c");
  return <ChatPanel clubId="c" inviteLink="https://x/join/t" meId={ME} onUnreadChange={onUnread} />;
}

function renderChat() {
  return renderWithProviders(<Harness />);
}

const list = () => screen.getByRole("list", { name: "ข้อความใน Chat" });

beforeEach(() => {
  FakeSocket.all = [];
  vi.stubGlobal("WebSocket", FakeSocket);
  // The connector asks with a plain GET why a socket closed before opening.
  vi.stubGlobal(
    "fetch",
    vi.fn(() => Promise.resolve(new Response(null, { status: 426 }))),
  );
  sessionStorage.clear();
});

afterEach(() => {
  cleanup();
  api.defaults.adapter = original;
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

describe("chat panel (task 040, US-10.1)", () => {
  it("shows the history with names, times and leavers, and resumes from its last seq (AC3, AC11, RT-W6)", async () => {
    fakeApi({
      "": {
        items: [
          msg(41, {
            body: "ดู https://example.com",
            sender: { id: "u3", displayName: "บอส", avatarUrl: null, hasLeft: true },
          }),
          msg(42, {
            sender: { id: ME, displayName: "มายด์", avatarUrl: null, hasLeft: false },
            body: "ไปวิ่งกัน",
          }),
        ],
        nextBefore: null,
      },
    });
    renderChat();
    socket().open();
    expect(await screen.findByText("ดู https://example.com")).toBeTruthy();
    expect(within(list()).queryByRole("link")).toBeNull(); // URLs are plain text (AC2)
    expect(within(list()).getByText("ออกจาก Club แล้ว")).toBeTruthy();
    expect(within(list()).getByText("บอส")).toBeTruthy();
    expect(within(list()).getAllByText("07:03 น.", { selector: "time" })).toHaveLength(2);
    expect(within(list()).getByText(/ส่งแล้ว/)).toBeTruthy();
    await waitFor(() => {
      expect(socket().of("chat.resume")).toEqual([
        { type: "chat.resume", payload: { afterSeq: 42 } },
      ]);
    });
    // Live messages join in order, once each.
    socket().say({ type: "chat.message", id: "44", payload: msg(44) });
    socket().say({ type: "chat.message", id: "43", payload: msg(43) });
    socket().say({ type: "chat.message", id: "44", payload: msg(44) });
    const bodies = within(list())
      .getAllByRole("listitem")
      .map((li) => li.querySelector("p")?.textContent);
    expect(bodies).toEqual(["ดู https://example.com", "ไปวิ่งกัน", "ข้อความ 43", "ข้อความ 44"]);
  });

  it("fills its popup: the header stays, the messages scroll, and ✕ closes it (US-10.1 AC12, C #65)", async () => {
    fakeApi({ "": { items: [msg(41)], nextBefore: null } });
    const onClose = vi.fn();
    renderWithProviders(<PopupHarness onClose={onClose} />);
    socket().open();
    await screen.findByText("ข้อความ 41");
    const section = screen.getByRole("heading", { name: "💬 Chat" }).closest("section");
    expect(section?.className).toContain("h-full");
    const scroller = list().parentElement;
    expect(scroller?.className).toContain("overflow-y-auto");
    expect(scroller?.className).toContain("flex-1");
    expect(scroller?.className).toContain("min-h-0");
    await userEvent.click(screen.getByRole("button", { name: "ปิดแชท" }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it("has no ✕ without onClose", async () => {
    fakeApi({ "": { items: [], nextBefore: null } });
    renderChat();
    socket().open();
    await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
    expect(screen.queryByRole("button", { name: "ปิดแชท" })).toBeNull();
  });

  it("fades in only the messages that arrive live, not the history or older pages (PRD 7.1 M6)", async () => {
    fakeApi({
      "": { items: [msg(41), msg(42)], nextBefore: "41" },
      "41": { items: [msg(39), msg(40)], nextBefore: null },
    });
    renderChat();
    socket().open();
    await screen.findByText("ข้อความ 42");
    const fading = () =>
      within(list())
        .getAllByRole("listitem")
        .filter((li) => li.className.includes("animate-fade-in"))
        .map((li) => li.querySelector("p")?.textContent);
    expect(fading()).toEqual([]);

    // An older page loads on top: still not news.
    await userEvent.click(screen.getByRole("button", { name: "ดูข้อความก่อนหน้า" }));
    await screen.findByText("ข้อความ 39");
    expect(fading()).toEqual([]);

    // A live one fades in; the ones before it do not.
    socket().say({ type: "chat.message", id: "43", payload: msg(43) });
    expect(fading()).toEqual(["ข้อความ 43"]);
  });

  it("waits for the history before resuming, and an empty room invites (PRD 6.2)", async () => {
    let release: () => void = () => undefined;
    const gate = new Promise<void>((r) => (release = r));
    const empty: ChatPage = { items: [], nextBefore: null };
    const adapter: Adapter = async (config) => {
      if (config.url === "/clubs/c/messages") await gate;
      const item = config.url === "/today" ? { today: "2026-11-25" } : empty;
      return { data: { data: { item } }, status: 200, statusText: "OK", headers: {}, config };
    };
    api.defaults.adapter = adapter;
    renderChat();
    socket().open();
    expect(screen.getByLabelText("กำลังโหลด Chat")).toBeTruthy();
    expect(socket().of("chat.resume")).toEqual([]);
    release();
    expect(await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋")).toBeTruthy();
    expect(screen.getByRole("button", { name: "🔗 คัดลอก Invite Link" })).toBeTruthy();
    await waitFor(() => {
      expect(socket().of("chat.resume")).toEqual([
        { type: "chat.resume", payload: { afterSeq: 0 } },
      ]);
    });
  });

  it("shows กำลังส่ง until the ack, then ส่งแล้ว, once (RT-W4, AC6)", async () => {
    fakeApi({ "": { items: [], nextBefore: null } });
    renderChat();
    socket().open();
    await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("พิมพ์ข้อความ"), "  กำลังจะออกไปเลย 💨  {Enter}");
    expect(within(list()).getByText("กำลังส่ง…")).toBeTruthy();
    const sent = socket().of("chat.send").at(0);
    expect(sent?.payload).toEqual({ body: "กำลังจะออกไปเลย 💨" });
    expect(sent?.id).toMatch(/^[0-9a-f-]{36}$/);
    const stored = msg(1, {
      clientMsgId: sent?.id ?? "",
      body: "กำลังจะออกไปเลย 💨",
      sender: { id: ME, displayName: "มายด์", avatarUrl: null, hasLeft: false },
    });
    socket().say({ type: "chat.ack", id: sent?.id, payload: stored });
    socket().say({ type: "chat.message", id: "1", payload: stored });
    expect(within(list()).queryByText("กำลังส่ง…")).toBeNull();
    expect(within(list()).getAllByText("กำลังจะออกไปเลย 💨")).toHaveLength(1);
    expect(within(list()).getByText(/ส่งแล้ว/)).toBeTruthy();
    expect(screen.getByLabelText<HTMLInputElement>("พิมพ์ข้อความ").value).toBe("");
  });

  it("an error fails the message; ลองใหม่ sends it again with the same id (AC6, E9)", async () => {
    fakeApi({ "": { items: [], nextBefore: null } });
    renderChat();
    socket().open();
    await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("พิมพ์ข้อความ"), "รอแป๊บนะ{Enter}");
    const id = socket().of("chat.send")[0]?.id;
    socket().say({ type: "error", id, payload: { code: "INTERNAL" } });
    expect(within(list()).getByRole("alert").textContent).toContain("ส่งไม่สำเร็จ");
    await user.click(within(list()).getByRole("button", { name: "ลองใหม่" }));
    expect(
      socket()
        .of("chat.send")
        .map((m) => m.id),
    ).toEqual([id, id]);
    expect(within(list()).getByText("กำลังส่ง…")).toBeTruthy();
  });

  it("fails a message with no ack in 10 seconds", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    fakeApi({ "": { items: [], nextBefore: null } });
    renderChat();
    socket().open();
    await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
    const user = userEvent.setup({ advanceTimers: (ms) => vi.advanceTimersByTime(ms) });
    await user.type(screen.getByLabelText("พิมพ์ข้อความ"), "ฮัลโหล{Enter}");
    expect(within(list()).getByText("กำลังส่ง…")).toBeTruthy();
    act(() => {
      vi.advanceTimersByTime(CHAT_ACK_TIMEOUT_MS);
    });
    expect(within(list()).getByRole("alert").textContent).toContain("ส่งไม่สำเร็จ");
  });

  it("fails at once when the socket isn't open, and shows it is reconnecting", async () => {
    fakeApi({ "": { items: [], nextBefore: null } });
    renderChat();
    socket().open();
    await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
    socket().drop();
    expect(screen.getByRole("status").textContent).toBe("กำลังเชื่อมต่อใหม่…");
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("พิมพ์ข้อความ"), "ส่งตอนหลุด{Enter}");
    expect(within(list()).getByRole("alert").textContent).toContain("ส่งไม่สำเร็จ");
  });

  it("on a new connection: unacked messages fail, resume from the last seq, and one the server did store comes back (E8, E9)", async () => {
    fakeApi({ "": { items: [msg(5)], nextBefore: null } });
    renderChat();
    const first = socket();
    first.open();
    await screen.findByText("ข้อความ 5");
    first.say({ type: "chat.message", id: "6", payload: msg(6) });
    const user = userEvent.setup();
    await user.type(screen.getByLabelText("พิมพ์ข้อความ"), "ถึงไหม{Enter}");
    const id = first.of("chat.send")[0]?.id ?? "";
    // The session expired (4401): refreshed, the connector opens a new socket at once.
    act(() => {
      first.onclose?.({ code: 4401 });
    });
    await waitFor(() => {
      expect(FakeSocket.all.length).toBe(2);
    });
    const second = socket();
    second.open();
    expect(within(list()).getByRole("alert").textContent).toContain("ส่งไม่สำเร็จ");
    await waitFor(() => {
      expect(second.of("chat.resume")).toEqual([{ type: "chat.resume", payload: { afterSeq: 6 } }]);
    });
    second.say({
      type: "chat.message",
      id: "7",
      payload: msg(7, {
        clientMsgId: id,
        body: "ถึงไหม",
        sender: { id: ME, displayName: "มายด์", avatarUrl: null, hasLeft: false },
      }),
    });
    expect(within(list()).queryByRole("alert")).toBeNull();
    expect(within(list()).getAllByText("ถึงไหม")).toHaveLength(1);
  });

  it("loads older messages on top with ดูข้อความก่อนหน้า, back to the first (AC8)", async () => {
    const calls = fakeApi({
      "": { items: [msg(51), msg(52)], nextBefore: "51" },
      "51": { items: [msg(1), msg(2)], nextBefore: null },
    });
    renderChat();
    socket().open();
    await screen.findByText("ข้อความ 51");
    await userEvent.setup().click(screen.getByRole("button", { name: "ดูข้อความก่อนหน้า" }));
    await screen.findByText("ข้อความ 1");
    expect(calls).toEqual(["", "51"]);
    const bodies = within(list())
      .getAllByRole("listitem")
      .map((li) => li.querySelector("p")?.textContent);
    expect(bodies).toEqual(["ข้อความ 1", "ข้อความ 2", "ข้อความ 51", "ข้อความ 52"]);
    expect(screen.queryByRole("button", { name: "ดูข้อความก่อนหน้า" })).toBeNull();
  });

  it("chat.resync reloads the latest page and resumes from it, dropping live messages so no gap hides", async () => {
    let latest: ChatPage = { items: [msg(1)], nextBefore: null };
    fakeApi({ "": () => latest, "150": { items: [msg(149)], nextBefore: null } });
    renderChat();
    socket().open();
    await screen.findByText("ข้อความ 1");
    socket().say({ type: "chat.message", id: "2", payload: msg(2) });
    expect(screen.getByText("ข้อความ 2")).toBeTruthy();
    latest = { items: [msg(150), msg(151)], nextBefore: "150" };
    socket().say({ type: "chat.resync", payload: {} });
    await screen.findByText("ข้อความ 151");
    // 2 then 150 would hide 3–149: only the latest page shows, older ones on scrolling.
    expect(screen.queryByText("ข้อความ 2")).toBeNull();
    expect(screen.getByRole("button", { name: "ดูข้อความก่อนหน้า" })).toBeTruthy();
    await waitFor(() => {
      expect(
        socket()
          .of("chat.resume")
          .map((m) => m.payload),
      ).toEqual([{ afterSeq: 1 }, { afterSeq: 151 }]);
    });
  });

  it("chat.resync after a seq the club never reached resumes from the new latest page, not the old seq", async () => {
    let latest: ChatPage = { items: [msg(1), msg(2), msg(3)], nextBefore: null };
    fakeApi({ "": () => latest });
    renderChat();
    socket().open();
    await screen.findByText("ข้อความ 3");
    // The club's chat was reset: its latest seq is now 1.
    latest = { items: [msg(1, { body: "ใหม่ 1" })], nextBefore: null };
    socket().say({ type: "chat.resync", payload: {} });
    await screen.findByText("ใหม่ 1");
    await waitFor(() => {
      expect(
        socket()
          .of("chat.resume")
          .map((m) => m.payload),
      ).toEqual([{ afterSeq: 3 }, { afterSeq: 1 }]);
    });
  });

  it("keeps unsent messages across a trip to Login and shows them as failed (E7)", async () => {
    sessionStorage.setItem(
      `thc.chat.unsent.${ME}.c`,
      JSON.stringify([
        { clientMsgId: "kept-1", body: "ยังไม่ได้ส่ง", createdAt: "2026-11-25T07:00:00Z" },
      ]),
    );
    fakeApi({ "": { items: [], nextBefore: null } });
    renderChat();
    socket().open();
    expect(await screen.findByText("ยังไม่ได้ส่ง")).toBeTruthy();
    expect(within(list()).getByRole("alert").textContent).toContain("ส่งไม่สำเร็จ");
    await userEvent.setup().click(within(list()).getByRole("button", { name: "ลองใหม่" }));
    expect(socket().of("chat.send")[0]).toEqual({
      type: "chat.send",
      id: "kept-1",
      payload: { body: "ยังไม่ได้ส่ง" },
    });
  });

  it("losing access fails what is still on its way (E5)", async () => {
    fakeApi({ "": { items: [], nextBefore: null } });
    renderChat();
    socket().open();
    await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
    await userEvent.setup().type(screen.getByLabelText("พิมพ์ข้อความ"), "อยู่ไหม{Enter}");
    expect(within(list()).getByText("กำลังส่ง…")).toBeTruthy();
    socket().say({ type: "access.revoked", payload: { reason: "removed" } });
    expect(within(list()).getByRole("alert").textContent).toContain("ส่งไม่สำเร็จ");
  });

  it("can't send an empty or over-1,000-character message (AC2)", async () => {
    fakeApi({ "": { items: [], nextBefore: null } });
    renderChat();
    socket().open();
    await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
    const send = screen.getByRole("button", { name: "ส่งข้อความ" });
    expect((send as HTMLButtonElement).disabled).toBe(true);
    const input = screen.getByLabelText("พิมพ์ข้อความ");
    const user = userEvent.setup();
    await user.click(input);
    await user.paste("ก".repeat(1001));
    expect((send as HTMLButtonElement).disabled).toBe(true);
    expect(screen.getByRole("alert").textContent).toContain("ข้อความยาวเกิน 1,000 ตัวอักษร");
    await user.keyboard("{Backspace}");
    expect((send as HTMLButtonElement).disabled).toBe(false);
  });
});

const MEMBERS = [
  { id: "u2", displayName: "ต้น" },
  { id: "u3", displayName: "แฟน" },
  { id: ME, displayName: "มายด์" },
];

function TypingHarness({ members = MEMBERS }: { members?: typeof MEMBERS }) {
  useClubSocket("c");
  useClubPresenceSync("c");
  return <ChatPanel clubId="c" inviteLink="https://x/join/t" meId={ME} members={members} />;
}

const typingLine = () => document.querySelector("[aria-live='polite']")?.textContent.trim() ?? "";
const typed = (from: string) => ({ type: "chat.typing", payload: { memberId: from } });
const ticks = (ms: number) => {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
};

async function openTypingRoom(strict = false, members = MEMBERS) {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  fakeApi({ "": { items: [], nextBefore: null } });
  renderWithProviders(
    strict ? (
      <StrictMode>
        <TypingHarness members={members} />
      </StrictMode>
    ) : (
      <TypingHarness members={members} />
    ),
  );
  socket().open();
  await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
}

describe("typing indicator (task 041, US-10.1 AC10, RT-W12)", () => {
  it("shows who is typing under the room and hides it after 5 seconds of silence", async () => {
    await openTypingRoom();
    expect(typingLine()).toBe("");
    socket().say(typed("u2"));
    expect(typingLine()).toBe("✍️ ต้นกำลังพิมพ์…");
    ticks(TYPING_EXPIRE_MS - 1);
    expect(typingLine()).toBe("✍️ ต้นกำลังพิมพ์…");
    ticks(1);
    expect(typingLine()).toBe("");
  });

  it("another typing signal keeps it going for 5 more seconds", async () => {
    await openTypingRoom();
    socket().say(typed("u2"));
    ticks(3_000);
    socket().say(typed("u2"));
    ticks(3_000);
    expect(typingLine()).toBe("✍️ ต้นกำลังพิมพ์…");
    ticks(2_000);
    expect(typingLine()).toBe("");
  });

  it("says how many are typing when more than one is: 2 คนกำลังพิมพ์…", async () => {
    await openTypingRoom();
    socket().say(typed("u2"));
    ticks(2_000);
    socket().say(typed("u3"));
    expect(typingLine()).toBe("✍️ 2 คนกำลังพิมพ์…");
    ticks(3_000); // the first one's 5 s are over
    expect(typingLine()).toBe("✍️ แฟนกำลังพิมพ์…");
  });

  it("goes away when that member's message arrives, and only theirs", async () => {
    await openTypingRoom();
    socket().say(typed("u2"));
    socket().say(typed("u3"));
    socket().say({ type: "chat.message", id: "1", payload: msg(1) }); // from u2
    expect(typingLine()).toBe("✍️ แฟนกำลังพิมพ์…");
  });

  it("a chat.typing that overtakes the member's message doesn't bring the indicator back", async () => {
    await openTypingRoom();
    socket().say({ type: "chat.message", id: "1", payload: msg(1) }); // from u2
    socket().say(typed("u2")); // sent before the message, arrived after it
    expect(typingLine()).toBe("");
    socket().say(typed("u3")); // others are not affected
    expect(typingLine()).toBe("✍️ แฟนกำลังพิมพ์…");
    ticks(TYPING_AFTER_MESSAGE_MS);
    socket().say(typed("u2")); // typing the next one
    expect(typingLine()).toBe("✍️ 2 คนกำลังพิมพ์…");
  });

  it("ignores my own typing, and says มีคนกำลังพิมพ์… when it can't name the typer", async () => {
    await openTypingRoom();
    socket().say(typed(ME));
    expect(typingLine()).toBe("");
    socket().say(typed("u9"));
    expect(typingLine()).toBe("✍️ มีคนกำลังพิมพ์…");
  });

  it("goes away when the member goes offline (presence.offline), not when only another is offline", async () => {
    await openTypingRoom();
    socket().say({
      type: "presence.snapshot",
      payload: {
        members: [
          { memberId: "u2", online: true, lastSeenAt: null },
          { memberId: "u3", online: true, lastSeenAt: null },
        ],
      },
    });
    socket().say(typed("u2"));
    socket().say(typed("u3"));
    socket().say({
      type: "presence.offline",
      payload: { memberId: "u3", lastSeenAt: "2026-11-25T07:00:00+07:00" },
    });
    expect(typingLine()).toBe("✍️ ต้นกำลังพิมพ์…");
  });

  it("clears when the connection drops: nothing about typing is replayed on the next one", async () => {
    await openTypingRoom();
    socket().say(typed("u2"));
    socket().drop();
    expect(typingLine()).toBe("");
  });

  it("works the same under StrictMode's double effects", async () => {
    await openTypingRoom(true);
    socket().say(typed("u2"));
    expect(typingLine()).toBe("✍️ ต้นกำลังพิมพ์…");
    ticks(TYPING_EXPIRE_MS);
    expect(typingLine()).toBe("");
  });

  it("clears its timers when the page goes away", async () => {
    await openTypingRoom();
    const before = vi.getTimerCount();
    socket().say(typed("u2"));
    expect(vi.getTimerCount()).toBeGreaterThan(before);
    cleanup();
    expect(vi.getTimerCount()).toBeLessThanOrEqual(before);
  });

  it("sends chat.typing while I type, at most once per interval, never for a blank box", async () => {
    await openTypingRoom();
    const user = userEvent.setup({ advanceTimers: (ms) => vi.advanceTimersByTime(ms) });
    const input = screen.getByLabelText("พิมพ์ข้อความ");
    await user.type(input, "   ");
    expect(socket().of("chat.typing")).toEqual([]);
    await user.type(input, "ก");
    await user.type(input, "ขค");
    expect(socket().of("chat.typing")).toEqual([{ type: "chat.typing" }]);
    ticks(TYPING_SEND_MS - 100);
    await user.type(input, "ง");
    expect(socket().of("chat.typing")).toHaveLength(1);
    ticks(100);
    await user.type(input, "จ");
    expect(socket().of("chat.typing")).toHaveLength(2);
  });

  it("deleting everything sends nothing, and the next message starts a new typing at once", async () => {
    await openTypingRoom();
    const user = userEvent.setup({ advanceTimers: (ms) => vi.advanceTimersByTime(ms) });
    const input = screen.getByLabelText("พิมพ์ข้อความ");
    await user.type(input, "ก");
    expect(socket().of("chat.typing")).toHaveLength(1);
    await user.clear(input);
    expect(socket().of("chat.typing")).toHaveLength(1);
    await user.type(input, "ข{Enter}"); // within the interval: not sent again
    expect(socket().of("chat.typing")).toHaveLength(1);
    await user.type(input, "ค"); // the message ended the typing: a new one goes at once
    expect(socket().of("chat.typing")).toHaveLength(2);
  });

  it("sends no typing while the socket isn't open", async () => {
    await openTypingRoom();
    socket().drop();
    const user = userEvent.setup({ advanceTimers: (ms) => vi.advanceTimersByTime(ms) });
    await user.type(screen.getByLabelText("พิมพ์ข้อความ"), "ก");
    expect(socket().of("chat.typing")).toEqual([]);
  });
});

describe("read marker from another tab (US-10.1 AC12, C #65)", () => {
  const KEY = `thc:chat-read:${ME}:c`;
  afterEach(() => {
    localStorage.clear();
  });

  it("follows a higher marker stored by another tab, ignores other keys and never goes down", async () => {
    localStorage.setItem(KEY, "40");
    fakeApi({ "": { items: [msg(41), msg(42), msg(43)], nextBefore: null } });
    const onUnread = vi.fn();
    renderWithProviders(<UnreadHarness onUnread={onUnread} />);
    socket().open();
    await waitFor(() => {
      expect(onUnread).toHaveBeenLastCalledWith(3, false);
    });
    const otherTab = (key: string, value: string) => {
      localStorage.setItem(key, value);
      act(() => {
        window.dispatchEvent(new StorageEvent("storage", { key, newValue: value }));
      });
    };
    otherTab(`thc:chat-read:${ME}:d`, "99"); // another club
    otherTab(`thc:chat-read:u2:c`, "99"); // another member on this browser
    expect(onUnread).toHaveBeenLastCalledWith(3, false);
    otherTab(KEY, "42");
    expect(onUnread).toHaveBeenLastCalledWith(1, false);
    otherTab(KEY, "41"); // lower: stays at 42
    expect(onUnread).toHaveBeenLastCalledWith(1, false);
    otherTab(KEY, "43");
    expect(onUnread).toHaveBeenLastCalledWith(0, false);
  });
});

describe("room header presence (task 056, US-11.1)", () => {
  const header = () => screen.queryByTestId("chat-presence")?.textContent.trim() ?? "";
  const snapshot = (...online: string[]) => {
    socket().say({
      type: "presence.snapshot",
      payload: {
        members: online.map((memberId) => ({ memberId, online: true, lastSeenAt: null })),
      },
    });
  };

  it("shows nothing before anyone is known to be online", async () => {
    await openTypingRoom();
    expect(header()).toBe("");
    snapshot();
    expect(header()).toBe("");
  });

  it("says คุณ for me, first, then the others in the members' order, and follows presence live", async () => {
    await openTypingRoom();
    snapshot("u2", ME);
    expect(header()).toBe("🟢 คุณ, ต้น อยู่ในห้อง");
    socket().say({ type: "presence.online", payload: { memberId: "u3" } });
    expect(header()).toBe("🟢 คุณ, ต้น, แฟน อยู่ในห้อง");
    socket().say({
      type: "presence.offline",
      payload: { memberId: "u2", lastSeenAt: "2026-11-25T07:00:00+07:00" },
    });
    expect(header()).toBe("🟢 คุณ, แฟน อยู่ในห้อง");
    socket().say({
      type: "presence.offline",
      payload: { memberId: "u3", lastSeenAt: "2026-11-25T07:00:00+07:00" },
    });
    expect(header()).toBe("🟢 คุณอยู่ในห้อง");
    expect(screen.getByRole("status").textContent).toContain("คุณอยู่ในห้อง");
    socket().say({
      type: "presence.offline",
      payload: { memberId: ME, lastSeenAt: "2026-11-25T07:00:00+07:00" },
    });
    expect(header()).toBe("");
  });

  it("counts the rest when more than 3 are online, keeps คุณ, and ignores people who are not members", async () => {
    await openTypingRoom(false, [...MEMBERS, { id: "u4", displayName: "บอส" }]);
    snapshot("u2", "u3", "u4", ME, "u9");
    expect(header()).toBe("🟢 คุณ, ต้น, แฟน และอีก 1 คน อยู่ในห้อง");
    snapshot("u2", "u9");
    expect(header()).toBe("🟢 ต้น อยู่ในห้อง");
  });

  it("finds me by id: a member with my name is still named", async () => {
    await openTypingRoom(false, [...MEMBERS, { id: "u5", displayName: "มายด์" }]);
    snapshot("u5");
    expect(header()).toBe("🟢 มายด์ อยู่ในห้อง");
    snapshot("u5", ME);
    expect(header()).toBe("🟢 คุณ, มายด์ อยู่ในห้อง");
  });
});
