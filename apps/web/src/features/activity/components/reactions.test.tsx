// @vitest-environment jsdom
import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ClubStreamListener } from "@/hooks/use-club-stream";
import { makeApiError } from "@/service/api-error";
import { renderWithProviders } from "@/test-utils";
import * as activityApi from "../api/activity-api";
import type { Activity, ActivityPage, ReactionGroup } from "../api/activity-api";
import * as reactionApi from "../api/reaction-api";
import { ActivityFeed } from "./activity-feed";
import { LONG_PRESS_MS } from "./reaction-bar";

vi.mock("../api/activity-api");
vi.mock("../api/reaction-api");

let streamListener: ClubStreamListener | undefined;
vi.mock("@/hooks/use-club-stream", () => ({
  useClubStreamEvents: (_clubId: string, l: ClubStreamListener) => {
    streamListener = l;
  },
}));

const me = { id: "me", displayName: "มายด์", isMe: true };
const ton = { id: "u2", displayName: "ต้น", isMe: false };
const fan = { id: "u3", displayName: "แฟน", isMe: false };

const group = (emoji: string, ...members: (typeof me)[]): ReactionGroup => ({
  emoji,
  count: members.length,
  members,
});

/** The check-in item of someone else (id 5, check-in ci5) with its reactions. */
const checkInItem = (
  reactions: ReactionGroup[] = [],
  myReaction: string | null = null,
  over: Partial<Activity> = {},
  checkIn: Partial<NonNullable<Activity["checkIn"]>> = {},
): Activity => ({
  id: "5",
  type: "checkin",
  createdAt: new Date(Date.now() - 5 * 60_000).toISOString(),
  actor: { id: "u3", displayName: "แฟน", avatarUrl: null, isMe: false, hasLeft: false },
  checkIn: {
    id: "ci5",
    date: "2026-11-25",
    message: "วิ่งแล้ว",
    isBackdated: false,
    hasPhoto: false,
    editedAt: null,
    createdAt: "2026-11-25T06:58:00+07:00",
    ...checkIn,
  },
  changedFields: [],
  goal: null,
  reactions,
  myReaction,
  reaction: null,
  ...over,
});

/** "ต้น กด 🔥 ให้ Check-in ของ แฟน" */
const reactionItem = (id: number, emoji: string): Activity => ({
  ...checkInItem(),
  id: String(id),
  type: "reaction",
  checkIn: null,
  actor: { id: "u2", displayName: "ต้น", avatarUrl: null, isMe: false, hasLeft: false },
  reaction: { emoji, checkInId: "ci5", owner: fan },
});

const page = (items: Activity[]): ActivityPage => ({ items, nextBefore: null });

function send(type: string, data: unknown) {
  act(() => {
    streamListener?.({ kind: "event", message: { id: "1", type, data } });
  });
}

function renderFeed() {
  return renderWithProviders(
    <ActivityFeed
      clubId="c1"
      inviteLink="https://app.test/join/abc"
      me={{ id: "me", displayName: "มายด์" }}
    />,
  );
}

const feedItem = (id: string): HTMLElement => {
  const li = document.querySelector(`[data-activity-id="${id}"]`);
  if (!(li instanceof HTMLElement)) throw new Error(`no item ${id}`);
  return li;
};
/** The chip of an emoji inside an item or the photo viewer ("🔥 2"). */
const chip = (scope: HTMLElement, emoji: string): HTMLElement =>
  within(scope).getByRole("button", { name: new RegExp(`^${emoji} \\d`) });
/** The texts of the chips ("🔥 2"), without ＋. */
const chipText = (scope: HTMLElement): string[] =>
  within(scope)
    .getAllByRole("button")
    .map((b) => b.textContent)
    .filter((t) => /\d/.test(t));

beforeEach(() => {
  streamListener = undefined;
});

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
  vi.useRealTimers();
});

describe("reaction chips (US-8.1 AC2, AC6)", () => {
  it("shows a chip per emoji with its count, mine highlighted", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([checkInItem([group("🔥", ton, me), group("👏", fan)], "🔥")]),
    );
    renderFeed();
    await screen.findByText("แฟน");
    const item = feedItem("5");
    expect(chip(item, "🔥").textContent).toBe("🔥 2");
    expect(chip(item, "🔥").getAttribute("aria-pressed")).toBe("true");
    expect(chip(item, "👏").textContent).toBe("👏 1");
    expect(chip(item, "👏").getAttribute("aria-pressed")).toBe("false");
    expect(within(item).getByRole("button", { name: "เพิ่ม Reaction" })).toBeTruthy();
  });

  it("shows only ＋ for a check-in nobody reacted to", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem()]));
    renderFeed();
    await screen.findByText("แฟน");
    expect(chipText(feedItem("5"))).toEqual([]);
    expect(within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" })).toBeTruthy();
  });

  it("lists who gave a reaction on hover and hides it again (AC6)", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([checkInItem([group("🔥", ton, me)], "🔥")]),
    );
    renderFeed();
    await screen.findByText("แฟน");
    const user = userEvent.setup();
    await user.hover(chip(feedItem("5"), "🔥"));
    expect(screen.getByRole("tooltip").textContent).toBe("🔥 ต้น, คุณ");
    await user.unhover(chip(feedItem("5"), "🔥"));
    expect(screen.queryByRole("tooltip")).toBeNull();
  });

  it("lists who gave it on a long press, and the release is not a tap (AC6, phone)", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem([group("🔥", ton)])]));
    renderFeed();
    await screen.findByText("แฟน");
    const button = chip(feedItem("5"), "🔥");
    fireEvent.pointerDown(button, { pointerType: "touch" });
    act(() => {
      vi.advanceTimersByTime(LONG_PRESS_MS + 10);
    });
    expect(screen.getByRole("tooltip").textContent).toBe("🔥 ต้น");
    fireEvent.pointerUp(button, { pointerType: "touch" });
    fireEvent.click(button);
    expect(reactionApi.setReaction).not.toHaveBeenCalled();
    // Letting go does not keep it open for good: it goes after a few seconds.
    expect(screen.getByRole("tooltip")).toBeTruthy();
    act(() => {
      vi.advanceTimersByTime(4000);
    });
    expect(screen.queryByRole("tooltip")).toBeNull();
    // A quick touch is a tap and reacts.
    vi.mocked(reactionApi.setReaction).mockResolvedValue({ reactions: [], myReaction: "🔥" });
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem([group("🔥", ton, me)], "🔥"));
    fireEvent.pointerDown(button, { pointerType: "touch" });
    fireEvent.pointerUp(button, { pointerType: "touch" });
    fireEvent.click(button);
    await waitFor(() => {
      expect(reactionApi.setReaction).toHaveBeenCalledWith("c1", "ci5", "🔥");
    });
  });
});

describe("giving, changing and taking back a reaction (US-8.1 AC3)", () => {
  it("opens the five choices above ＋ and closes them with Escape", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem()]));
    renderFeed();
    await screen.findByText("แฟน");
    const user = userEvent.setup();
    const plus = within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" });
    await user.click(plus);
    const menu = screen.getByRole("menu", { name: "เลือก Reaction" });
    expect(
      within(menu)
        .getAllByRole("menuitemradio")
        .map((b) => b.textContent),
    ).toEqual(["🔥", "👏", "💪", "❤️", "🎉"]);
    expect(plus.getAttribute("aria-expanded")).toBe("true");
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).toBeNull();
    expect(document.activeElement).toBe(plus);
  });

  it("walks the choices with the arrow keys and picks with Enter", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem()]));
    vi.mocked(reactionApi.setReaction).mockResolvedValue({ reactions: [], myReaction: "💪" });
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem());
    renderFeed();
    await screen.findByText("แฟน");
    const user = userEvent.setup();
    await user.click(within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" }));
    expect(document.activeElement?.textContent).toBe("🔥");
    await user.keyboard("{ArrowRight}{ArrowRight}");
    expect(document.activeElement?.textContent).toBe("💪");
    await user.keyboard("{ArrowLeft}{ArrowLeft}{ArrowLeft}");
    expect(document.activeElement?.textContent).toBe("🎉"); // wraps round
    await user.keyboard("{ArrowRight}{ArrowRight}{ArrowRight}{Enter}");
    expect(reactionApi.setReaction).toHaveBeenCalledWith("c1", "ci5", "💪");
  });

  it("shows my reaction at once, then what the server says", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem([group("🔥", ton)])]));
    let answer: (v: { reactions: ReactionGroup[]; myReaction: string }) => void = () => undefined;
    vi.mocked(reactionApi.setReaction).mockReturnValue(
      new Promise((resolve) => {
        answer = resolve;
      }),
    );
    // The server's item, where the friend's 👏 has arrived meanwhile.
    vi.mocked(activityApi.getActivity).mockResolvedValue(
      checkInItem([group("🔥", ton, me), group("👏", fan)], "🔥"),
    );
    renderFeed();
    await screen.findByText("แฟน");
    const user = userEvent.setup();
    await user.click(within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" }));
    await user.click(screen.getByRole("menuitemradio", { name: "ไฟ" }));
    // Before the answer: mine is counted and highlighted.
    expect(chip(feedItem("5"), "🔥").textContent).toBe("🔥 2");
    expect(chip(feedItem("5"), "🔥").getAttribute("aria-pressed")).toBe("true");
    expect(screen.queryByRole("menu")).toBeNull();
    expect(reactionApi.setReaction).toHaveBeenCalledWith("c1", "ci5", "🔥");
    expect(activityApi.getActivity).not.toHaveBeenCalled();

    await act(async () => {
      answer({ reactions: [], myReaction: "🔥" });
      await Promise.resolve();
    });
    await waitFor(() => {
      expect(chip(feedItem("5"), "👏").textContent).toBe("👏 1");
    });
    expect(activityApi.getActivity).toHaveBeenCalledWith("c1", "5");
    expect(chip(feedItem("5"), "🔥").textContent).toBe("🔥 2");
  });

  it("changes my emoji: the old chip loses me, the new one gains me", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([checkInItem([group("🔥", me)], "🔥")]),
    );
    vi.mocked(reactionApi.setReaction).mockResolvedValue({ reactions: [], myReaction: "👏" });
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem([group("👏", me)], "👏"));
    renderFeed();
    await screen.findByText("แฟน");
    const user = userEvent.setup();
    await user.click(within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" }));
    await user.click(screen.getByRole("menuitemradio", { name: "ปรบมือ" }));
    expect(reactionApi.setReaction).toHaveBeenCalledWith("c1", "ci5", "👏");
    expect(chipText(feedItem("5"))).toEqual(["👏 1"]);
  });

  it("takes it back when its chip is pressed again, and when its emoji is chosen again", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([checkInItem([group("🔥", ton, me)], "🔥")]),
    );
    vi.mocked(reactionApi.removeReaction).mockResolvedValue({ reactions: [], myReaction: null });
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem([group("🔥", ton)], null));
    renderFeed();
    await screen.findByText("แฟน");
    const user = userEvent.setup();
    await user.click(chip(feedItem("5"), "🔥"));
    expect(reactionApi.removeReaction).toHaveBeenCalledWith("c1", "ci5");
    expect(reactionApi.setReaction).not.toHaveBeenCalled();
    expect(chip(feedItem("5"), "🔥").textContent).toBe("🔥 1");
    expect(chip(feedItem("5"), "🔥").getAttribute("aria-pressed")).toBe("false");
    await waitFor(() => {
      expect(activityApi.getActivity).toHaveBeenCalled();
    });

    // Choosing the emoji I have in the picker is the same press again.
    vi.mocked(reactionApi.setReaction).mockResolvedValue({ reactions: [], myReaction: "🔥" });
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem([group("🔥", ton, me)], "🔥"));
    await user.click(within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" }));
    await user.click(screen.getByRole("menuitemradio", { name: "ไฟ" }));
    expect(reactionApi.setReaction).toHaveBeenCalledWith("c1", "ci5", "🔥");
    await waitFor(() => {
      expect(chip(feedItem("5"), "🔥").getAttribute("aria-pressed")).toBe("true");
    });
    vi.mocked(reactionApi.removeReaction).mockClear();
    await user.click(within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" }));
    expect(screen.getByRole("menuitemradio", { name: "ไฟ" }).getAttribute("aria-checked")).toBe(
      "true",
    );
    await user.click(screen.getByRole("menuitemradio", { name: "ไฟ" }));
    expect(reactionApi.removeReaction).toHaveBeenCalledWith("c1", "ci5");
  });

  it("sends quick taps in order, then settles on the server's answer", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem()]));
    const calls: string[] = [];
    let release: () => void = () => undefined;
    vi.mocked(reactionApi.setReaction).mockImplementation(async (_c, _ci, emoji) => {
      calls.push(`set ${emoji}`);
      await new Promise<void>((resolve) => {
        release = resolve;
      });
      return { reactions: [], myReaction: emoji };
    });
    vi.mocked(reactionApi.removeReaction).mockImplementation(() => {
      calls.push("remove");
      return Promise.resolve({ reactions: [], myReaction: null });
    });
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem());
    renderFeed();
    await screen.findByText("แฟน");
    const user = userEvent.setup();
    await user.click(within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" }));
    await user.click(screen.getByRole("menuitemradio", { name: "ไฟ" }));
    // A second tap on my chip while the first is still going.
    await user.click(chip(feedItem("5"), "🔥"));
    expect(calls).toEqual(["set 🔥"]);
    await act(async () => {
      release();
      await Promise.resolve();
    });
    await waitFor(() => {
      expect(calls).toEqual(["set 🔥", "remove"]);
    });
    // One fetch for the whole burst, after the last request.
    await waitFor(() => {
      expect(activityApi.getActivity).toHaveBeenCalledTimes(1);
    });
    expect(chipText(feedItem("5"))).toEqual([]);
  });

  it("keeps my newest tap when the stream echoes an older one", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem()]));
    const release: (() => void)[] = [];
    vi.mocked(reactionApi.setReaction).mockImplementation(async (_c, _ci, emoji) => {
      await new Promise<void>((resolve) => {
        release.push(resolve);
      });
      return { reactions: [], myReaction: emoji };
    });
    // What the server has at each moment: the answer to the first tap, then both.
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem([group("🔥", me)], "🔥"));
    renderFeed();
    await screen.findByText("แฟน");
    const user = userEvent.setup();
    const plus = () => within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" });
    await user.click(plus());
    await user.click(screen.getByRole("menuitemradio", { name: "ไฟ" }));
    await user.click(plus());
    await user.click(screen.getByRole("menuitemradio", { name: "กล้าม" }));
    expect(chip(feedItem("5"), "💪").getAttribute("aria-pressed")).toBe("true");
    // The echo of the first request arrives while the second is waiting.
    send("reaction.set", { checkInId: "ci5", memberId: "me", checkInActivityId: "5" });
    await act(async () => {
      await Promise.resolve();
    });
    await waitFor(() => {
      expect(release).toHaveLength(1);
    });
    expect(activityApi.getActivity).not.toHaveBeenCalled();
    expect(chip(feedItem("5"), "💪").getAttribute("aria-pressed")).toBe("true");
    // Both are answered: one fetch, and it is the final state.
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem([group("💪", me)], "💪"));
    await act(async () => {
      release[0]();
      await Promise.resolve();
    });
    await waitFor(() => {
      expect(release).toHaveLength(2);
    });
    await act(async () => {
      release[1]();
      await Promise.resolve();
    });
    await waitFor(() => {
      expect(activityApi.getActivity).toHaveBeenCalledTimes(1);
    });
    expect(chip(feedItem("5"), "💪").getAttribute("aria-pressed")).toBe("true");
    expect(screen.queryByRole("button", { name: /^🔥/ })).toBeNull();
  });

  it("opens the picker on the emoji I gave", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([checkInItem([group("💪", me)], "💪")]),
    );
    renderFeed();
    await screen.findByText("แฟน");
    await userEvent
      .setup()
      .click(within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" }));
    expect(document.activeElement).toBe(screen.getByRole("menuitemradio", { name: "กล้าม" }));
  });

  it("tells me when it fails and shows what the server has", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem()]));
    vi.mocked(reactionApi.setReaction).mockRejectedValue(makeApiError(500, "INTERNAL", "พัง"));
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem());
    renderFeed();
    await screen.findByText("แฟน");
    const user = userEvent.setup();
    await user.click(within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" }));
    await user.click(screen.getByRole("menuitemradio", { name: "ไฟ" }));
    expect(await screen.findByText("ทำรายการไม่สำเร็จ · ลองใหม่")).toBeTruthy();
    await waitFor(() => {
      expect(chipText(feedItem("5"))).toEqual([]);
    });
  });

  it("drops a check-in that was cancelled meanwhile (the server says not found)", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem()]));
    vi.mocked(reactionApi.setReaction).mockRejectedValue(
      makeApiError(404, "CHECKIN_NOT_FOUND", "ไม่พบ Check-in นี้"),
    );
    vi.mocked(activityApi.getActivity).mockRejectedValue(
      makeApiError(404, "ACTIVITY_NOT_FOUND", "ไม่พบรายการนี้"),
    );
    renderFeed();
    await screen.findByText("แฟน");
    const user = userEvent.setup();
    await user.click(within(feedItem("5")).getByRole("button", { name: "เพิ่ม Reaction" }));
    await user.click(screen.getByRole("menuitemradio", { name: "ไฟ" }));
    await waitFor(() => {
      expect(screen.queryByText("แฟน")).toBeNull();
    });
  });
});

describe("reactions from the club stream (US-8.1 AC7, RT-S2)", () => {
  it("shows a friend's reaction: their item on top and the new count, data from the API", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem()]));
    vi.mocked(activityApi.getActivity).mockImplementation((_club, id) =>
      Promise.resolve(id === "6" ? reactionItem(6, "🔥") : checkInItem([group("🔥", ton)])),
    );
    renderFeed();
    await screen.findByText("แฟน");
    send("reaction.set", {
      checkInId: "ci5",
      memberId: "u2",
      activityId: "6",
      checkInActivityId: "5",
    });
    await screen.findByText(/กด 🔥 ให้ Check-in ของ/);
    const row = within(feedItem("6"));
    expect(row.getByText("ต้น")).toBeTruthy();
    expect(row.getByText("แฟน")).toBeTruthy();
    await waitFor(() => {
      expect(chip(feedItem("5"), "🔥").textContent).toBe("🔥 1");
    });
    expect(
      within(screen.getByRole("list", { name: "รายการ Activity" }))
        .getAllByRole("listitem")
        .map((li) => li.getAttribute("data-activity-id")),
    ).toEqual(["6", "5"]);
    expect(activityApi.getActivities).toHaveBeenCalledTimes(1);
  });

  it("changes the emoji of their item in place, once however often it is announced", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([reactionItem(6, "🔥"), checkInItem([group("🔥", ton)])]),
    );
    vi.mocked(activityApi.getActivity).mockImplementation((_club, id) =>
      Promise.resolve(id === "6" ? reactionItem(6, "👏") : checkInItem([group("👏", ton)])),
    );
    renderFeed();
    await screen.findByText(/กด 🔥 ให้ Check-in ของ/);
    const ev = { checkInId: "ci5", memberId: "u2", activityId: "6", checkInActivityId: "5" };
    send("reaction.set", ev);
    send("reaction.set", ev);
    await screen.findByText(/กด 👏 ให้ Check-in ของ/);
    await waitFor(() => {
      expect(chip(feedItem("5"), "👏").textContent).toBe("👏 1");
    });
    expect(document.querySelectorAll('[data-activity-id="6"]')).toHaveLength(1);
    expect(screen.queryByText(/กด 🔥 ให้ Check-in ของ/)).toBeNull();
  });

  it("updates only the counts for a reaction to their own check-in (no item of its own)", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([checkInItem()]));
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem([group("❤️", fan)]));
    renderFeed();
    await screen.findByText("แฟน");
    send("reaction.set", { checkInId: "ci5", memberId: "u3", checkInActivityId: "5" });
    await waitFor(() => {
      expect(chip(feedItem("5"), "❤️").textContent).toBe("❤️ 1");
    });
    expect(activityApi.getActivity).toHaveBeenCalledTimes(1);
    expect(activityApi.getActivity).toHaveBeenCalledWith("c1", "5");
  });

  it("takes their item away and updates the counts when they take it back", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([reactionItem(6, "🔥"), checkInItem([group("🔥", ton)])]),
    );
    vi.mocked(activityApi.getActivity).mockResolvedValue(checkInItem());
    renderFeed();
    await screen.findByText(/กด 🔥 ให้ Check-in ของ/);
    send("reaction.deleted", {
      checkInId: "ci5",
      memberId: "u2",
      activityId: "6",
      checkInActivityId: "5",
    });
    await waitFor(() => {
      expect(screen.queryByText(/กด 🔥 ให้ Check-in ของ/)).toBeNull();
    });
    await waitFor(() => {
      expect(chipText(feedItem("5"))).toEqual([]);
    });
    // The item is only dropped; no fetch for it.
    expect(activityApi.getActivity).toHaveBeenCalledTimes(1);
    expect(activityApi.getActivity).toHaveBeenCalledWith("c1", "5");
  });

  it("removes the check-in and every reaction to it when it is cancelled (E10)", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([
        reactionItem(8, "👏"),
        reactionItem(7, "🔥"),
        checkInItem([group("🔥", ton), group("👏", fan)]),
        checkInItem([], null, { id: "4" }, { id: "ci4" }),
      ]),
    );
    renderFeed();
    await screen.findAllByText("แฟน");
    send("checkin.deleted", { checkInId: "ci5", memberId: "u3", activityId: "5" });
    await waitFor(() => {
      expect(
        within(screen.getByRole("list", { name: "รายการ Activity" }))
          .getAllByRole("listitem")
          .map((li) => li.getAttribute("data-activity-id")),
      ).toEqual(["4"]);
    });
    expect(activityApi.getActivity).not.toHaveBeenCalled();
  });

  it("reloads the feed when a reaction arrives while it is loading", async () => {
    let finish: (p: ActivityPage) => void = () => undefined;
    vi.mocked(activityApi.getActivities).mockReturnValueOnce(
      new Promise((resolve) => {
        finish = resolve;
      }),
    );
    vi.mocked(activityApi.getActivities).mockResolvedValueOnce(
      page([checkInItem([group("🔥", ton)])]),
    );
    renderFeed();
    send("reaction.set", {
      checkInId: "ci5",
      memberId: "u2",
      activityId: "6",
      checkInActivityId: "5",
    });
    await waitFor(() => {
      expect(activityApi.getActivities).toHaveBeenCalledTimes(2);
    });
    finish(page([checkInItem()]));
    await screen.findByText("แฟน");
    await waitFor(() => {
      expect(chip(feedItem("5"), "🔥").textContent).toBe("🔥 1");
    });
    expect(activityApi.getActivity).not.toHaveBeenCalled();
  });
});

describe("reactions in the full photo (task 013, PRD 6.2)", () => {
  it("shows them under the photo and follows the stream; ✕ closes it", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([checkInItem([group("🔥", ton)], null, {}, { hasPhoto: true })]),
    );
    vi.mocked(activityApi.getActivity).mockResolvedValue(
      checkInItem([group("🔥", ton, me)], "🔥", {}, { hasPhoto: true }),
    );
    renderFeed();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "ดูรูป Check-in ของ แฟน" }));
    const viewer = screen.getByRole("dialog", { name: "ดูรูป Check-in" });
    expect(within(viewer).getByText(/แฟน ·/)).toBeTruthy();
    expect(chip(viewer, "🔥").textContent).toBe("🔥 1");
    // A reaction from the stream shows in the open photo too.
    send("reaction.set", { checkInId: "ci5", memberId: "me", checkInActivityId: "5" });
    await waitFor(() => {
      expect(chip(viewer, "🔥").textContent).toBe("🔥 2");
    });
    // And I can react from it.
    vi.mocked(reactionApi.removeReaction).mockResolvedValue({ reactions: [], myReaction: null });
    await user.click(chip(viewer, "🔥"));
    expect(reactionApi.removeReaction).toHaveBeenCalledWith("c1", "ci5");
    await user.click(within(viewer).getByRole("button", { name: "ปิด" }));
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("Escape closes the choices first and the photo after", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([checkInItem([], null, {}, { hasPhoto: true })]),
    );
    renderFeed();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "ดูรูป Check-in ของ แฟน" }));
    const viewer = screen.getByRole("dialog", { name: "ดูรูป Check-in" });
    await user.click(within(viewer).getByRole("button", { name: "เพิ่ม Reaction" }));
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).toBeNull();
    expect(screen.getByRole("dialog", { name: "ดูรูป Check-in" })).toBeTruthy();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("closes by itself when the check-in is cancelled", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([checkInItem([], null, {}, { hasPhoto: true })]),
    );
    renderFeed();
    await userEvent
      .setup()
      .click(await screen.findByRole("button", { name: "ดูรูป Check-in ของ แฟน" }));
    expect(screen.getByRole("dialog")).toBeTruthy();
    send("checkin.deleted", { checkInId: "ci5", memberId: "u3", activityId: "5" });
    await waitFor(() => {
      expect(screen.queryByRole("dialog")).toBeNull();
    });
  });
});
