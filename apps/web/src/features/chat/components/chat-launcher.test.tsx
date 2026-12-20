// @vitest-environment jsdom
import { act, cleanup, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useClubSocket } from "@/hooks/use-club-socket";
import { api } from "@/service/api";
import { renderWithProviders } from "@/test-utils";
import type { ChatMessage } from "../api/chat-api";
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

function fakeApi(items: ChatMessage[]) {
  const calls: string[] = [];
  const adapter: Adapter = (config) => {
    calls.push(config.url ?? "");
    const item =
      config.url === "/today"
        ? { today: "2026-11-25" }
        : config.url === "/clubs/c/messages"
          ? { items, nextBefore: null }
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

/** From md up (tablet and desktop) or a phone. */
function screenIs(wide: boolean) {
  vi.stubGlobal("matchMedia", (query: string) => ({
    matches: wide && query === "(min-width: 48rem)",
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }));
}

/** The page owns the socket (task 039); the launcher only shows the room. */
function Page({ aboveCheckInBar = false }: { aboveCheckInBar?: boolean }) {
  useClubSocket("c");
  return (
    <>
      <p>หน้า Club</p>
      <ChatLauncher
        clubId="c"
        inviteLink="https://x/join/t"
        meId={ME}
        aboveCheckInBar={aboveCheckInBar}
      />
    </>
  );
}

const fab = () => screen.getByRole("button", { name: /^เปิดแชท/ });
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
  screenIs(true);
});

afterEach(() => {
  cleanup();
  api.defaults.adapter = original;
  vi.unstubAllGlobals();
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
    expect(fab().getAttribute("aria-label")).toBe("เปิดแชท (ข้อความใหม่ 1)");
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

  it("shows 9+ past nine", async () => {
    fakeApi([]);
    renderWithProviders(<Page />);
    socket().open();
    await screen.findByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋");
    for (let seq = 1; seq <= 12; seq++) socket().say({ type: "chat.message", payload: msg(seq) });
    expect(screen.getByTestId("chat-unread").textContent).toBe("9+");
  });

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
    const user = userEvent.setup();
    await user.click(fab());
    expect(popup().getAttribute("aria-modal")).toBe("true");
    expect(popup().className).toContain("max-md:inset-0");
    expect(screen.getByText("หน้า Club").closest("[inert]")).not.toBeNull();
    // The toast region stays readable above it (task 055).
    expect(document.querySelector("[data-toast-region]")?.hasAttribute("inert")).toBe(false);
    await user.click(screen.getByRole("button", { name: "ปิดแชท" }));
    expect(screen.getByText("หน้า Club").closest("[inert]")).toBeNull();
    expect(document.activeElement).toBe(fab());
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
