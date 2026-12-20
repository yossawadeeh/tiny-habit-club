// @vitest-environment jsdom
import { act, cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Dialog } from "@/components/dialog";
import { useClubSocket } from "@/hooks/use-club-socket";
import { api } from "@/service/api";
import { renderWithProviders } from "@/test-utils";
import type { ChatMessage } from "../api/chat-api";
import { forgetReadMarkersInMemory } from "../utils/read-marker";
import { ChatLauncher } from "./chat-launcher";

const ME = "u1";

function msg(seq: number, sender = "u2"): ChatMessage {
  return {
    seq,
    clientMsgId: `c-${String(seq)}`,
    body: `ข้อความ ${String(seq)}`,
    sentAt: "2026-11-25T07:03:00+07:00",
    sender: {
      id: sender,
      displayName: sender === ME ? "มายด์" : "ต้น",
      avatarUrl: null,
      hasLeft: false,
    },
  };
}

/** The club page's WebSocket, driven by the test as the server. */
class FakeSocket {
  static all: FakeSocket[] = [];
  onopen: (() => void) | null = null;
  onmessage: ((e: { data: string }) => void) | null = null;
  onclose: ((e: { code: number }) => void) | null = null;
  onerror: (() => void) | null = null;
  closed = false;
  constructor(readonly url: string) {
    FakeSocket.all.push(this);
  }
  send() {
    // chat.resume and pings: not looked at here.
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
}

const socket = () => {
  const s = FakeSocket.all.at(-1);
  if (!s) throw new Error("no socket");
  return s;
};

const original = api.defaults.adapter;
type Adapter = Extract<NonNullable<typeof original>, (...args: never[]) => unknown>;

/** The history the API answers with; `items` may be a getter, read on each request. */
function fakeApi(items: ChatMessage[] | (() => ChatMessage[]), nextBefore: string | null = null) {
  const calls: string[] = [];
  const adapter: Adapter = (config) => {
    calls.push(config.url ?? "");
    const item =
      config.url === "/today"
        ? { today: "2026-11-25" }
        : config.url === "/clubs/c/messages"
          ? { items: typeof items === "function" ? items() : items, nextBefore }
          : undefined;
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

/** From md up (tablet and desktop) or a phone; returns a function that resizes it later. */
function screenIs(wide: boolean) {
  let matches = wide;
  const listeners = new Set<() => void>();
  vi.stubGlobal("matchMedia", (query: string) => ({
    get matches() {
      return matches && query === "(min-width: 48rem)";
    },
    media: query,
    addEventListener: (_: string, l: () => void) => listeners.add(l),
    removeEventListener: (_: string, l: () => void) => listeners.delete(l),
  }));
  return (next: boolean) => {
    act(() => {
      matches = next;
      for (const l of listeners) l();
    });
  };
}

/** The page owns the socket (task 039); the launcher only shows the room. */
function Page({
  aboveCheckInBar = false,
  dialog = false,
}: {
  aboveCheckInBar?: boolean;
  /** Another popup of the page (a photo, a check-in sheet) opened over the chat. */
  dialog?: boolean;
}) {
  useClubSocket("c");
  return (
    <>
      <p>หน้า Club</p>
      {dialog ? (
        <Dialog title="ดูรูป Check-in" onClose={() => undefined}>
          <button type="button">หนึ่ง</button>
          <button type="button">สอง</button>
        </Dialog>
      ) : null}
      <ChatLauncher
        clubId="c"
        inviteLink="https://x/join/t"
        meId={ME}
        aboveCheckInBar={aboveCheckInBar}
      />
    </>
  );
}

const fab = () => screen.getByRole("button", { name: /^เปิดแชท/, hidden: true });
const tab = (shiftKey = false) => fireEvent.keyDown(window, { key: "Tab", shiftKey });
const popup = () => {
  const el = document.getElementById("club-chat-popup");
  if (!el) throw new Error("no popup");
  return el;
};

beforeEach(() => {
  FakeSocket.all = [];
  vi.stubGlobal("WebSocket", FakeSocket);
  vi.stubGlobal(
    "fetch",
    vi.fn(() => Promise.resolve(new Response(null, { status: 426 }))),
  );
  sessionStorage.clear();
  localStorage.clear();
  screenIs(true);
});

afterEach(() => {
  cleanup();
  api.defaults.adapter = original;
  vi.unstubAllGlobals();
  vi.restoreAllMocks(); // Storage.prototype spies, even when a test failed
  forgetReadMarkersInMemory();
});

describe("chat launcher: the floating 💬 button (US-10.1 AC12, C #65)", () => {
  it("starts closed, with the room already loaded behind it", async () => {
    const calls = fakeApi([msg(41)]);
    renderWithProviders(<Page />);
    socket().open();
    expect(fab().getAttribute("aria-expanded")).toBe("false");
    expect(fab().getAttribute("aria-controls")).toBe("club-chat-popup");
    expect(popup().hidden).toBe(true);
    // Mounted while closed: the history loads and new messages keep coming in.
    await waitFor(() => {
      expect(calls).toContain("/clubs/c/messages");
    });
  });

  it("opens with the cursor in the message box, and the button closes it and gets the focus back", async () => {
    fakeApi([msg(41)]);
    renderWithProviders(<Page />);
    socket().open();
    const user = userEvent.setup();
    await user.click(fab());
    expect(popup().hidden).toBe(false);
    expect(fab().getAttribute("aria-expanded")).toBe("true");
    expect(await screen.findByText("ข้อความ 41")).toBeTruthy();
    expect(document.activeElement).toBe(screen.getByLabelText("พิมพ์ข้อความ"));
    await user.click(fab());
    expect(popup().hidden).toBe(true);
    expect(document.activeElement).toBe(fab());
  });

  it("closes with ✕ and with Esc, and the focus goes back to the button", async () => {
    fakeApi([]);
    renderWithProviders(<Page />);
    socket().open();
    const user = userEvent.setup();
    await user.click(fab());
    await user.click(screen.getByRole("button", { name: "ปิดแชท" }));
    expect(popup().hidden).toBe(true);
    expect(document.activeElement).toBe(fab());

    await user.click(fab());
    expect(document.activeElement).toBe(screen.getByLabelText("พิมพ์ข้อความ"));
    await user.keyboard("{Escape}");
    expect(popup().hidden).toBe(true);
    expect(document.activeElement).toBe(fab());
  });

  it("counts new messages from others while closed, not mine, and opening clears it", async () => {
    fakeApi([msg(41)]);
    renderWithProviders(<Page />);
    socket().open();
    // ByText finds it in the closed (hidden) popup: the history is in.
    await screen.findByText("ข้อความ 41");
    expect(screen.queryByTestId("chat-unread")).toBeNull();
    socket().say({ type: "chat.message", payload: msg(42) });
    socket().say({ type: "chat.message", payload: msg(43, ME) });
    expect(screen.getByTestId("chat-unread").textContent).toBe("1");
    expect(fab().getAttribute("aria-label")).toBe("เปิดแชท (มีข้อความใหม่ 1 ข้อความ)");
    socket().say({ type: "chat.message", payload: msg(44) });
    expect(screen.getByTestId("chat-unread").textContent).toBe("2");

    const user = userEvent.setup();
    await user.click(fab());
    expect(screen.queryByTestId("chat-unread")).toBeNull();
    expect(screen.getByText("ข้อความ 44")).toBeTruthy();
    // While open nothing counts.
    socket().say({ type: "chat.message", payload: msg(45) });
    expect(screen.queryByTestId("chat-unread")).toBeNull();
    await user.click(screen.getByRole("button", { name: "ปิดแชท" }));
    socket().say({ type: "chat.message", payload: msg(46) });
    expect(screen.getByTestId("chat-unread").textContent).toBe("1");
  });

  it("keeps the unread count across a reload: the read marker is stored per user and club (C #65)", async () => {
    let history = [msg(41)];
    fakeApi(() => history);
    renderWithProviders(<Page />);
    socket().open();
    await screen.findByText("ข้อความ 41");
    socket().say({ type: "chat.message", payload: msg(42) });
    socket().say({ type: "chat.message", payload: msg(43) });
    expect(screen.getByTestId("chat-unread").textContent).toBe("2");
    // Reload: the page starts over, the history now has both.
    cleanup();
    history = [msg(41), msg(42), msg(43)];
    FakeSocket.all = [];
    renderWithProviders(<Page />);
    socket().open();
    await screen.findByText("ข้อความ 43");
    await waitFor(() => {
      expect(screen.getByTestId("chat-unread").textContent).toBe("2");
    });
    expect(fab().getAttribute("aria-expanded")).toBe("false"); // still starts closed
    expect(localStorage.getItem(`thc:chat-read:${ME}:c`)).toBe("41");
  });

  it("the first time on this device the history counts as read, nothing as unread", async () => {
    fakeApi([msg(41), msg(42)]);
    renderWithProviders(<Page />);
    socket().open();
    await screen.findByText("ข้อความ 42");
    await waitFor(() => {
      expect(localStorage.getItem(`thc:chat-read:${ME}:c`)).toBe("42");
    });
    expect(screen.queryByTestId("chat-unread")).toBeNull();
  });

  it("counts what came after the stored marker, from others only, exactly up to 99", async () => {
    localStorage.setItem(`thc:chat-read:${ME}:c`, "40");
    const history = [msg(39), msg(40), msg(41), msg(42, ME), msg(43)];
    fakeApi(history);
    renderWithProviders(<Page />);
    socket().open();
    await waitFor(() => {
      expect(screen.getByTestId("chat-unread").textContent).toBe("2");
    });
    cleanup();
    FakeSocket.all = [];
    fakeApi(Array.from({ length: 12 }, (_, i) => msg(41 + i)));
    renderWithProviders(<Page />);
    socket().open();
    await waitFor(() => {
      expect(screen.getByTestId("chat-unread").textContent).toBe("12");
    });
    expect(fab().getAttribute("aria-label")).toBe("เปิดแชท (มีข้อความใหม่ 12 ข้อความ)");
  });

  it("adds + when older unread may be beyond the loaded page, and loads nothing more to find out", async () => {
    localStorage.setItem(`thc:chat-read:${ME}:c`, "10");
    const calls = fakeApi(
      Array.from({ length: 50 }, (_, i) => msg(41 + i)),
      "40",
    );
    renderWithProviders(<Page />);
    socket().open();
    await waitFor(() => {
      expect(screen.getByTestId("chat-unread").textContent).toBe("50+");
    });
    expect(fab().getAttribute("aria-label")).toBe("เปิดแชท (มีข้อความใหม่ 50 ข้อความขึ้นไป)");
    expect(calls.filter((u) => u === "/clubs/c/messages")).toHaveLength(1);
  });

  it("no + when the loaded page starts right after the marker", async () => {
    localStorage.setItem(`thc:chat-read:${ME}:c`, "40");
    fakeApi([msg(41), msg(42), msg(43)], "41");
    renderWithProviders(<Page />);
    socket().open();
    await waitFor(() => {
      expect(screen.getByTestId("chat-unread").textContent).toBe("3");
    });
  });

  it("opening marks everything read, and what arrives while open is read too", async () => {
    localStorage.setItem(`thc:chat-read:${ME}:c`, "40");
    fakeApi([msg(41), msg(42)]);
    renderWithProviders(<Page />);
    socket().open();
    await waitFor(() => {
      expect(screen.getByTestId("chat-unread").textContent).toBe("2");
    });
    const user = userEvent.setup();
    await user.click(fab());
    expect(localStorage.getItem(`thc:chat-read:${ME}:c`)).toBe("42");
    socket().say({ type: "chat.message", payload: msg(43) });
    expect(localStorage.getItem(`thc:chat-read:${ME}:c`)).toBe("43");
    await user.click(fab());
    expect(screen.queryByTestId("chat-unread")).toBeNull();
    // Closing keeps the marker; the next one from a friend counts.
    socket().say({ type: "chat.message", payload: msg(44) });
    expect(screen.getByTestId("chat-unread").textContent).toBe("1");
    expect(localStorage.getItem(`thc:chat-read:${ME}:c`)).toBe("43");
  });

  it("still counts when storage is blocked, in memory", async () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("SecurityError");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("QuotaExceededError");
    });
    fakeApi([msg(41)]);
    renderWithProviders(<Page />);
    socket().open();
    await screen.findByText("ข้อความ 41");
    socket().say({ type: "chat.message", payload: msg(42) });
    expect(screen.getByTestId("chat-unread").textContent).toBe("1");
  });

  it("when only writing is blocked (quota), what was read stays read after a remount", async () => {
    localStorage.setItem(`thc:chat-read:${ME}:c`, "40");
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("QuotaExceededError");
    });
    fakeApi([msg(41), msg(42)]);
    renderWithProviders(<Page />);
    socket().open();
    await waitFor(() => {
      expect(screen.getByTestId("chat-unread").textContent).toBe("2");
    });
    const user = userEvent.setup();
    await user.click(fab()); // read 41 and 42
    await user.click(fab());
    cleanup();
    FakeSocket.all = [];
    renderWithProviders(<Page />);
    socket().open();
    await screen.findByText("ข้อความ 42");
    expect(screen.queryByTestId("chat-unread")).toBeNull();
  });

  it("shows 99+ past 99", async () => {
    fakeApi([]);
    renderWithProviders(<Page />);
    socket().open();
    await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
    // One batch (one render pass), not 99 renders: the page is heavy and parallel runs timed out at 5s.
    act(() => {
      for (let seq = 1; seq <= 99; seq++) socket().say({ type: "chat.message", payload: msg(seq) });
    });
    await waitFor(() => {
      expect(screen.getByTestId("chat-unread").textContent).toBe("99");
    });
    socket().say({ type: "chat.message", payload: msg(100) });
    await waitFor(() => {
      expect(screen.getByTestId("chat-unread").textContent).toBe("99+");
    });
    expect(fab().getAttribute("aria-label")).toBe("เปิดแชท (มีข้อความใหม่ 99 ข้อความขึ้นไป)");
  }, 20_000);

  it("never opens a socket of its own: the page's one stays open while it opens and closes (F10, US-11.1 AC1)", async () => {
    fakeApi([]);
    renderWithProviders(<Page />);
    socket().open();
    const user = userEvent.setup();
    await user.click(fab());
    await user.click(fab());
    await user.click(fab());
    expect(FakeSocket.all).toHaveLength(1);
    expect(socket().closed).toBe(false);
  });

  it("is a box beside the button from md up, and the page behind stays usable (non-modal)", async () => {
    fakeApi([]);
    renderWithProviders(<Page />);
    socket().open();
    await userEvent.setup().click(fab());
    expect(popup().getAttribute("role")).toBe("dialog");
    expect(popup().getAttribute("aria-modal")).not.toBe("true");
    expect(popup().getAttribute("aria-labelledby")).toBe("chat-title");
    expect(popup().className).toContain("md:w-[380px]");
    expect(popup().className).toContain("md:right-[116px]");
    expect(popup().className).toContain("md:bottom-10");
    expect(screen.getByText("หน้า Club").closest("[inert]")).toBeNull();
  });

  it("is a full-screen sheet on a phone that keeps the focus inside until closed", async () => {
    screenIs(false);
    fakeApi([]);
    renderWithProviders(<Page />);
    socket().open();
    await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
    const user = userEvent.setup();
    await user.click(fab());
    expect(popup().getAttribute("aria-modal")).toBe("true");
    expect(popup().className).toContain("max-md:inset-0");
    expect(screen.getByText("หน้า Club").closest("[inert]")).not.toBeNull();
    // The toast region stays readable above it (task 055).
    expect(document.querySelector("[data-toast-region]")?.hasAttribute("inert")).toBe(false);
    // Tab cycles inside: ✕, the invite button, the message box (➤ is disabled while empty).
    const close = screen.getByRole("button", { name: "ปิดแชท" });
    const input = screen.getByLabelText("พิมพ์ข้อความ");
    expect(document.activeElement).toBe(input);
    tab();
    expect(document.activeElement).toBe(close);
    tab(true);
    expect(document.activeElement).toBe(input);
    // Never out to the 💬 button or the page behind.
    fab().focus();
    tab();
    expect(document.activeElement).toBe(close);
    await user.click(close);
    expect(screen.getByText("หน้า Club").closest("[inert]")).toBeNull();
    expect(document.activeElement).toBe(fab());
  });

  it("leaves Tab to a dialog opened over the phone sheet", async () => {
    screenIs(false);
    fakeApi([]);
    const { rerender } = renderWithProviders(<Page />);
    socket().open();
    await userEvent.setup().click(fab());
    rerender(<Page dialog />);
    const dialog = screen.getByRole("dialog", { name: "ดูรูป Check-in" });
    const two = screen.getByRole("button", { name: "สอง" });
    const close = screen.getByRole("button", { name: "ปิด" });
    // The dialog is on top: the chat goes inert under it.
    expect(popup().closest("[inert]")).not.toBeNull();
    expect(dialog.closest("[inert]")).toBeNull();
    two.focus();
    tab();
    expect(document.activeElement).toBe(close);
    tab(true);
    expect(document.activeElement).toBe(two);
    // From a middle control Tab is the browser's: nobody pulls the focus away.
    const one = screen.getByRole("button", { name: "หนึ่ง" });
    one.focus();
    expect(tab()).toBe(true); // not prevented
    expect(document.activeElement).toBe(one);
    expect(popup().contains(document.activeElement)).toBe(false);
  });

  it("keeps a dialog usable when the screen narrows to a phone under it", async () => {
    const resize = screenIs(true);
    fakeApi([]);
    const { rerender } = renderWithProviders(<Page />);
    socket().open();
    await userEvent.setup().click(fab());
    rerender(<Page dialog />);
    const dialog = screen.getByRole("dialog", { name: "ดูรูป Check-in" });
    resize(false);
    expect(popup().getAttribute("aria-modal")).toBe("true");
    // The chat's sheet must not make the dialog above it inert.
    expect(dialog.closest("[inert]")).toBeNull();
    expect(screen.getByText("หน้า Club").closest("[inert]")).not.toBeNull();
  });

  it("opens at the latest message again after reading older ones, without loading an older page", async () => {
    const calls = fakeApi([msg(41), msg(42)], "41");
    renderWithProviders(<Page />);
    socket().open();
    await screen.findByText("ข้อความ 42");
    const user = userEvent.setup();
    await user.click(fab());
    const list = screen.getByRole("list", { name: "ข้อความใน Chat" }).parentElement;
    if (!list) throw new Error("no scroller");
    Object.defineProperty(list, "scrollHeight", { configurable: true, value: 1000 });
    Object.defineProperty(list, "clientHeight", { configurable: true, value: 300 });
    // Scrolled up to read, then closed: hidden boxes lose their scroll position.
    list.scrollTop = 0;
    fireEvent.scroll(list);
    await user.click(fab());
    list.scrollTop = 0;
    const loads = calls.filter((c) => c === "/clubs/c/messages").length;
    await user.click(fab());
    expect(list.scrollTop).toBe(1000);
    expect(calls.filter((c) => c === "/clubs/c/messages")).toHaveLength(loads);
  });

  it("does not count a message twice when a resync or a resume brings it again", async () => {
    let history = [msg(41)];
    fakeApi(() => history);
    renderWithProviders(<Page />);
    socket().open();
    await screen.findByText("ข้อความ 41");
    socket().say({ type: "chat.message", payload: msg(42) });
    expect(screen.getByTestId("chat-unread").textContent).toBe("1");
    // A resync loads the latest page again (42 is in it now) ...
    history = [msg(41), msg(42)];
    socket().say({ type: "chat.resync", payload: {} });
    await waitFor(() => {
      expect(screen.getAllByText("ข้อความ 42")).toHaveLength(1);
    });
    expect(screen.getByTestId("chat-unread").textContent).toBe("1");
    // ... and a resume replays what came after the last seq, 42 included.
    socket().say({ type: "chat.message", payload: msg(42) });
    expect(screen.getByTestId("chat-unread").textContent).toBe("1");
    socket().say({ type: "chat.message", payload: msg(43) });
    expect(screen.getByTestId("chat-unread").textContent).toBe("2");
  });

  it("sits above the bottom menu on a phone, and above the pinned check-in button while it shows", () => {
    fakeApi([]);
    const { rerender } = renderWithProviders(<Page />);
    expect(fab().className).toContain(
      "max-md:bottom-[calc(57px+16px+env(safe-area-inset-bottom))]",
    );
    rerender(<Page aboveCheckInBar />);
    expect(fab().className).toContain(
      "max-md:bottom-[calc(57px+84px+16px+env(safe-area-inset-bottom))]",
    );
    expect(fab().className).toContain("md:bottom-10");
    expect(fab().className).toContain("md:right-10");
  });
});
