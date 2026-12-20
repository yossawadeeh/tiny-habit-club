// @vitest-environment jsdom
import { act, cleanup, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ClubStreamListener } from "@/hooks/use-club-stream";
import { makeApiError } from "@/service/api-error";
import { renderWithProviders } from "@/test-utils";
import * as activityApi from "../api/activity-api";
import type { Activity, ActivityPage } from "../api/activity-api";
import { ActivityFeed } from "./activity-feed";

vi.mock("../api/activity-api");

// The club page's stream: the feed subscribes here; the test sends events.
let streamListener: ClubStreamListener | undefined;
vi.mock("@/hooks/use-club-stream", () => ({
  useClubStreamEvents: (_clubId: string, l: ClubStreamListener) => {
    streamListener = l;
  },
}));

const minutesAgo = (m: number) => new Date(Date.now() - m * 60_000).toISOString();

const activity = (
  id: number,
  over: Partial<Activity> = {},
  ci: Partial<NonNullable<Activity["checkIn"]>> = {},
): Activity => ({
  id: String(id),
  type: "checkin",
  createdAt: minutesAgo(5),
  actor: {
    id: `u${String(id)}`,
    displayName: `คน${String(id)}`,
    avatarUrl: null,
    isMe: false,
    hasLeft: false,
  },
  checkIn: {
    id: `ci${String(id)}`,
    date: "2026-11-25",
    message: null,
    isBackdated: false,
    hasPhoto: false,
    editedAt: null,
    createdAt: minutesAgo(5),
    ...ci,
  },
  changedFields: [],
  goal: null,
  reactions: [],
  myReaction: null,
  reaction: null,
  ...over,
});

/** A club event item (task 022): the actor is "คน<id>" unless overridden. */
const eventItem = (id: number, type: string, over: Partial<Activity> = {}): Activity =>
  activity(id, { type, checkIn: null, ...over });

const page = (items: Activity[], nextBefore: string | null = null): ActivityPage => ({
  items,
  nextBefore,
});

function send(type: string, data: unknown) {
  act(() => {
    streamListener?.({ kind: "event", message: { id: "1", type, data } });
  });
}

function renderFeed() {
  return renderWithProviders(<ActivityFeed clubId="c1" inviteLink="https://app.test/join/abc" />);
}

const feedList = () => screen.getByRole("list", { name: "รายการ Activity" });
const names = () =>
  within(feedList())
    .getAllByRole("listitem")
    .map((li) => li.getAttribute("data-activity-id"));

beforeEach(() => {
  streamListener = undefined;
});

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe("ActivityFeed states (PRD 6.2)", () => {
  it("shows a skeleton while loading", () => {
    vi.mocked(activityApi.getActivities).mockReturnValue(new Promise(() => undefined));
    renderFeed();
    expect(screen.getByLabelText("กำลังโหลด Activity").getAttribute("aria-busy")).toBe("true");
  });

  it("shows the error with a retry button", async () => {
    vi.mocked(activityApi.getActivities)
      .mockRejectedValueOnce(makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด"))
      .mockResolvedValueOnce(page([activity(1)]));
    renderFeed();
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("โหลด Activity ไม่สำเร็จ");
    await userEvent.setup().click(within(alert).getByRole("button", { name: "ลองใหม่" }));
    expect(await screen.findByText("คน1")).toBeTruthy();
  });

  it("invites the first check-in in an empty club and copies the invite link", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([]));
    renderFeed();
    expect(await screen.findByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!")).toBeTruthy();
    const user = userEvent.setup();
    const writeText = vi.spyOn(navigator.clipboard, "writeText").mockResolvedValue();
    await user.click(screen.getByRole("button", { name: "🔗 คัดลอก Invite Link" }));
    expect(writeText).toHaveBeenCalledWith("https://app.test/join/abc");
    expect(await screen.findByText("คัดลอกลิงก์แล้ว")).toBeTruthy();
  });
});

describe("ActivityFeed in the page's grid (Layout D, C #65)", () => {
  it("fills its grid cell from 1200px and scrolls the list inside, under a title that stays", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([activity(1)]));
    renderWithProviders(<ActivityFeed clubId="c1" inviteLink="https://app.test/join/abc" fill />);
    await screen.findByText("คน1");
    const section = screen.getByRole("heading", { name: "⚡ Activity" }).closest("section");
    expect(section?.className).toContain("min-[1200px]:h-full");
    const scroller = feedList().parentElement;
    expect(scroller?.className).toContain("overflow-y-auto");
    expect(scroller?.className).toContain("min-[1200px]:flex-1");
    expect(scroller?.className).toContain("min-[1200px]:min-h-0");
    expect(scroller?.className).toContain("min-[1200px]:max-h-none");
    // The title is outside the scrolling box, so it stays in place.
    expect(scroller?.contains(screen.getByRole("heading", { name: "⚡ Activity" }))).toBe(false);
  });

  it("keeps its 560px box below that, and without fill", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([activity(1)]));
    renderFeed();
    await screen.findByText("คน1");
    const scroller = feedList().parentElement;
    expect(scroller?.className).toContain("md:max-h-[560px]");
    expect(scroller?.className).not.toContain("min-[1200px]:flex-1");
  });
});

describe("ActivityFeed items (US-9.1, US-6.1, US-6.2, US-5.1)", () => {
  it("shows the check-in with message, edited, backdated and left labels", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([
        activity(
          2,
          { actor: { id: "u2", displayName: "แฟน", avatarUrl: null, isMe: false, hasLeft: true } },
          {
            message: "5 กม. ลมเย็น",
            editedAt: minutesAgo(1),
            isBackdated: true,
            date: "2026-11-24",
          },
        ),
        activity(1, {
          actor: { id: "me", displayName: "มายด์", avatarUrl: null, isMe: true, hasLeft: false },
        }),
      ]),
    );
    renderFeed();
    const [theirs, mine] = within(
      await screen.findByRole("list", { name: "รายการ Activity" }),
    ).getAllByRole("listitem");
    expect(theirs.textContent).toContain("แฟน");
    expect(theirs.textContent).toContain("ออกจาก Club แล้ว");
    expect(theirs.textContent).toContain("“5 กม. ลมเย็น”");
    expect(theirs.textContent).toContain("แก้ไขแล้ว");
    expect(theirs.textContent).toContain("ย้อนหลัง อ. 24 พ.ย. 2569");
    expect(theirs.textContent).toContain("5 นาทีที่แล้ว");
    expect(mine.textContent).toContain("มายด์ (คุณ)");
    expect(mine.textContent).not.toContain("ออกจาก Club แล้ว");
    expect(mine.textContent).not.toContain("แก้ไขแล้ว");
    expect(mine.textContent).not.toContain("ย้อนหลัง");
  });

  it("shows relative times per PRD 7.3", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([
        activity(4, { createdAt: new Date(Date.now() - 10_000).toISOString() }),
        activity(3, { createdAt: minutesAgo(12) }),
        activity(2, { createdAt: minutesAgo(3 * 60 + 5) }),
        activity(1, { createdAt: "2026-11-01T08:00:00+07:00" }),
      ]),
    );
    renderFeed();
    const items = within(await screen.findByRole("list", { name: "รายการ Activity" })).getAllByRole(
      "listitem",
    );
    expect(items[0]?.textContent).toContain("เมื่อสักครู่");
    expect(items[1]?.textContent).toContain("12 นาทีที่แล้ว");
    expect(items[2]?.textContent).toContain("3 ชั่วโมงที่แล้ว");
    expect(items[3]?.textContent).toContain("อา. 1 พ.ย. 2569");
  });

  it("opens the full photo from the thumbnail (US-6.1 AC1.7)", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([activity(1, {}, { hasPhoto: true, message: "วิ่งเช้า" })]),
    );
    renderFeed();
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "ดูรูป Check-in ของ คน1" }));
    const viewer = screen.getByRole("dialog", { name: "ดูรูป Check-in" });
    expect(within(viewer).getByRole("img", { name: "รูป Check-in เต็มจอ" }).getAttribute("src")).toBe(
      "/api/clubs/c1/check-ins/ci1/photo",
    );
  });

  it("loads older items when asked (US-9.1 AC2)", async () => {
    vi.mocked(activityApi.getActivities)
      .mockResolvedValueOnce(page([activity(6), activity(5)], "5"))
      .mockResolvedValueOnce(page([activity(4)]));
    renderFeed();
    await screen.findByText("คน6");
    await userEvent.setup().click(screen.getByRole("button", { name: "ดูรายการเก่ากว่า" }));
    await screen.findByText("คน4");
    expect(vi.mocked(activityApi.getActivities).mock.lastCall?.slice(0, 2)).toEqual(["c1", "5"]);
    expect(names()).toEqual(["6", "5", "4"]);
    expect(screen.queryByRole("button", { name: "ดูรายการเก่ากว่า" })).toBeNull();
  });

  it("offers a retry when an older page fails", async () => {
    vi.mocked(activityApi.getActivities)
      .mockResolvedValueOnce(page([activity(6)], "6"))
      .mockRejectedValueOnce(makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด"))
      .mockResolvedValueOnce(page([activity(5)]));
    renderFeed();
    await screen.findByText("คน6");
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "ดูรายการเก่ากว่า" }));
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("โหลดรายการเก่ากว่าไม่สำเร็จ");
    await user.click(within(alert).getByRole("button", { name: "ลองใหม่" }));
    await screen.findByText("คน5");
  });
});

describe("ActivityFeed loads older items on scrolling (US-9.1 AC2)", () => {
  // jsdom has no IntersectionObserver: this one reports the end of the list
  // as in view once `inView` is set, on observe() and when told to.
  let inView = false;
  const observers = new Set<FakeObserver>();
  class FakeObserver {
    constructor(private readonly cb: IntersectionObserverCallback) {}
    observe() {
      observers.add(this);
      if (inView) {
        queueMicrotask(() => {
          this.fire();
        });
      }
    }
    disconnect() {
      observers.delete(this);
    }
    fire() {
      if (!observers.has(this)) return;
      this.cb(
        [{ isIntersecting: inView } as IntersectionObserverEntry],
        this as unknown as IntersectionObserver,
      );
    }
  }
  const scrollToEnd = () => {
    inView = true;
    act(() => {
      for (const o of observers) o.fire();
    });
  };

  beforeEach(() => {
    inView = false;
    observers.clear();
    vi.stubGlobal("IntersectionObserver", FakeObserver);
  });
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("loads the next page when the end of the list comes into view", async () => {
    vi.mocked(activityApi.getActivities)
      .mockResolvedValueOnce(page([activity(6)], "6"))
      .mockResolvedValueOnce(page([activity(5)]));
    renderFeed();
    await screen.findByText("คน6");
    scrollToEnd();
    await screen.findByText("คน5");
    expect(vi.mocked(activityApi.getActivities).mock.lastCall?.slice(0, 2)).toEqual(["c1", "6"]);
  });

  it("waits for a reload in flight, then loads the next page", async () => {
    let finishReload: (p: ActivityPage) => void = () => undefined;
    vi.mocked(activityApi.getActivities)
      .mockResolvedValueOnce(page([activity(6)], "6"))
      .mockReturnValueOnce(
        new Promise((resolve) => {
          finishReload = resolve;
        }),
      )
      .mockResolvedValueOnce(page([activity(5)]));
    renderFeed();
    await screen.findByText("คน6");
    act(() => {
      streamListener?.({ kind: "resync" });
    });
    await waitFor(() => {
      expect(activityApi.getActivities).toHaveBeenCalledTimes(2);
    });
    scrollToEnd();
    await act(async () => {
      finishReload(page([activity(7), activity(6)], "6"));
      await Promise.resolve();
    });
    await screen.findByText("คน7");
    await screen.findByText("คน5");
    expect(vi.mocked(activityApi.getActivities).mock.lastCall?.slice(0, 2)).toEqual(["c1", "6"]);
    expect(names()).toEqual(["7", "6", "5"]);
  });
});

describe("ActivityFeed live updates from the club stream (US-9.1 AC3, US-6.1 AC4)", () => {
  it("puts a new check-in on top once, however often it is announced", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([activity(1)]));
    vi.mocked(activityApi.getActivity).mockResolvedValue(activity(2));
    renderFeed();
    await screen.findByText("คน1");
    send("checkin.created", { checkInId: "ci2", activityId: "2" });
    send("checkin.created", { checkInId: "ci2", activityId: "2" });
    await screen.findByText("คน2");
    await waitFor(() => {
      expect(activityApi.getActivity).toHaveBeenCalledTimes(2);
    });
    expect(names()).toEqual(["2", "1"]);
    expect(activityApi.getActivities).toHaveBeenCalledTimes(1);
  });

  it("removes a cancelled check-in without a trace (US-6.3 AC2)", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([activity(2), activity(1)]));
    renderFeed();
    await screen.findByText("คน2");
    send("checkin.deleted", { checkInId: "ci2", activityId: "2" });
    await waitFor(() => {
      expect(screen.queryByText("คน2")).toBeNull();
    });
    expect(names()).toEqual(["1"]);
    expect(activityApi.getActivity).not.toHaveBeenCalled();
  });

  it("updates an edited message in place, no new item (US-6.1 AC1.4)", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([activity(2), activity(1, {}, { message: "ก่อน" })]),
    );
    vi.mocked(activityApi.getActivity).mockResolvedValue(
      activity(1, {}, { message: "หลัง", editedAt: minutesAgo(0) }),
    );
    renderFeed();
    await screen.findByText("“ก่อน”");
    send("checkin.updated", { checkInId: "ci1", activityId: "1" });
    await screen.findByText("“หลัง”");
    expect(names()).toEqual(["2", "1"]);
  });

  it("skips a check-in that was cancelled before it could be fetched", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([activity(1)]));
    vi.mocked(activityApi.getActivity).mockRejectedValue(
      makeApiError(404, "ACTIVITY_NOT_FOUND", "ไม่พบรายการนี้"),
    );
    renderFeed();
    await screen.findByText("คน1");
    send("checkin.created", { checkInId: "ci3", activityId: "3" });
    send("checkin.deleted", { checkInId: "ci3", activityId: "3" });
    await waitFor(() => {
      expect(activityApi.getActivity).toHaveBeenCalledTimes(1);
    });
    expect(names()).toEqual(["1"]);
  });

  it("loads again when the stream opens during the first load, which may have missed a change", async () => {
    let finishFirst: (p: ActivityPage) => void = () => undefined;
    vi.mocked(activityApi.getActivities)
      .mockReturnValueOnce(
        new Promise((resolve) => {
          finishFirst = resolve;
        }),
      )
      .mockResolvedValueOnce(page([activity(1)]));
    renderFeed();
    act(() => {
      streamListener?.({ kind: "resync" });
    });
    await waitFor(() => {
      expect(activityApi.getActivities).toHaveBeenCalledTimes(2);
    });
    finishFirst(page([]));
    expect(await screen.findByText("คน1")).toBeTruthy();
    expect(screen.queryByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!")).toBeNull();
  });

  it("keeps a live item that arrives while an older page is loading", async () => {
    let finishItem: (a: Activity) => void = () => undefined;
    let finishOlder: (p: ActivityPage) => void = () => undefined;
    vi.mocked(activityApi.getActivities)
      .mockResolvedValueOnce(page([activity(6), activity(5)], "5"))
      .mockReturnValueOnce(
        new Promise((resolve) => {
          finishOlder = resolve;
        }),
      )
      .mockResolvedValue(page([activity(7), activity(6), activity(5)], "5"));
    vi.mocked(activityApi.getActivity).mockReturnValue(
      new Promise((resolve) => {
        finishItem = resolve;
      }),
    );
    renderFeed();
    await screen.findByText("คน6");
    send("checkin.created", { checkInId: "ci7", activityId: "7" });
    await waitFor(() => {
      expect(activityApi.getActivity).toHaveBeenCalledTimes(1);
    });
    await userEvent.setup().click(screen.getByRole("button", { name: "ดูรายการเก่ากว่า" }));
    await waitFor(() => {
      expect(activityApi.getActivities).toHaveBeenCalledTimes(2);
    });
    await act(async () => {
      finishItem(activity(7));
      await Promise.resolve();
    });
    await act(async () => {
      finishOlder(page([activity(4)]));
      await Promise.resolve();
    });
    await waitFor(() => {
      expect(names()).toContain("7");
    });
  });

  it("does not cancel a reload in flight to load older items", async () => {
    let finishReload: (p: ActivityPage) => void = () => undefined;
    vi.mocked(activityApi.getActivities)
      .mockResolvedValueOnce(page([activity(6)], "6"))
      .mockReturnValueOnce(
        new Promise((resolve) => {
          finishReload = resolve;
        }),
      )
      .mockResolvedValue(page([activity(5)]));
    renderFeed();
    await screen.findByText("คน6");
    act(() => {
      streamListener?.({ kind: "resync" });
    });
    await waitFor(() => {
      expect(activityApi.getActivities).toHaveBeenCalledTimes(2);
    });
    await userEvent.setup().click(screen.getByRole("button", { name: "ดูรายการเก่ากว่า" }));
    await act(async () => {
      finishReload(page([activity(7), activity(6)], "6"));
      await Promise.resolve();
    });
    await screen.findByText("คน7");
    expect(activityApi.getActivities).toHaveBeenCalledTimes(2);
  });

  it("reloads the feed on resync, and when a member leaves (their ออกจาก Club แล้ว label)", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([activity(1)]));
    renderFeed();
    await screen.findByText("คน1");
    act(() => {
      streamListener?.({ kind: "resync" });
    });
    await waitFor(() => {
      expect(activityApi.getActivities).toHaveBeenCalledTimes(2);
    });
    send("member.left", { memberId: "u1" });
    await waitFor(() => {
      expect(activityApi.getActivities).toHaveBeenCalledTimes(3);
    });
  });

  it("reloads when a member joins, so a returning member's ออกจาก Club แล้ว chip clears (E13)", async () => {
    const leftActor = { id: "u1", displayName: "บอส", avatarUrl: null, isMe: false, hasLeft: true };
    vi.mocked(activityApi.getActivities)
      .mockResolvedValueOnce(page([activity(1, { actor: leftActor })]))
      .mockResolvedValueOnce(
        page([
          eventItem(2, "member_joined", { actor: { ...leftActor, hasLeft: false } }),
          activity(1, { actor: { ...leftActor, hasLeft: false } }),
        ]),
      );
    renderFeed();
    const first = await screen.findByText("บอส");
    expect(first.closest("li")?.textContent).toContain("ออกจาก Club แล้ว");
    send("member.joined", { memberId: "u1", activityId: "2" });
    await waitFor(() => {
      expect(names()).toEqual(["2", "1"]);
    });
    expect(feedList().textContent).not.toContain("ออกจาก Club แล้ว");
  });

  it("puts a club change on top from its activityId, once (US-9.1 AC3, RT-S2)", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([activity(1)]));
    vi.mocked(activityApi.getActivity).mockResolvedValue(
      eventItem(2, "club_updated", { changedFields: ["name", "emoji"] }),
    );
    renderFeed();
    await screen.findByText("คน1");
    send("club.updated", { memberId: "u2", activityId: "2" });
    send("club.updated", { memberId: "u2", activityId: "2" });
    await screen.findByText(/แก้ข้อมูล Club: ชื่อ, Emoji/);
    await waitFor(() => {
      expect(activityApi.getActivity).toHaveBeenCalledTimes(2);
    });
    expect(names()).toEqual(["2", "1"]);
    expect(activityApi.getActivities).toHaveBeenCalledTimes(1);
  });
});

describe("ActivityFeed club events (US-9.1 AC1, US-5.1 AC6, US-5.2 AC3, US-3.2 AC2, PRD 7.3)", () => {
  const me = { id: "me", displayName: "มายด์", avatarUrl: null, isMe: true, hasLeft: false };

  async function textsOf(items: Activity[]) {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page(items));
    renderFeed();
    await screen.findByRole("list", { name: "รายการ Activity" });
    return within(feedList())
      .getAllByRole("listitem")
      .map((li) => li.textContent);
  }

  it("says who joined, left and was removed", async () => {
    const texts = await textsOf([
      eventItem(3, "member_removed"),
      eventItem(2, "member_left"),
      eventItem(1, "member_joined", { actor: me }),
    ]);
    expect(texts[0]).toContain("คน3 ถูกลบออกจาก Club");
    expect(texts[1]).toContain("คน2 ออกจาก Club");
    expect(texts[2]).toContain("มายด์ (คุณ) เข้าร่วม Club");
    expect(texts[2]).toContain("5 นาทีที่แล้ว");
  });

  it("names the fields one save changed, in one item", async () => {
    const texts = await textsOf([
      eventItem(2, "club_updated", { actor: me, changedFields: ["name", "description", "emoji"] }),
      eventItem(1, "club_updated", { changedFields: ["description"] }),
    ]);
    expect(texts[0]).toContain("มายด์ (คุณ) แก้ข้อมูล Club: ชื่อ, คำอธิบาย, Emoji");
    expect(texts[1]).toContain("คน1 แก้ข้อมูล Club: คำอธิบาย");
  });

  it("announces a pending goal with its start date and goal (PRD 7.3, US-3.2 AC2)", async () => {
    const texts = await textsOf([
      eventItem(2, "goal_pending", {
        goal: { type: "daily", target: 1, effectiveFrom: "2026-11-29" },
      }),
      eventItem(1, "goal_pending", {
        goal: { type: "weekly", target: 3, effectiveFrom: "2026-12-20" },
      }),
    ]);
    expect(texts[0]).toContain("ตั้งแต่ อา. 29 พ.ย. 2569 เป้าของ Club จะเปลี่ยนเป็น ☀️ ทุกวัน");
    expect(texts[1]).toContain(
      "ตั้งแต่ อา. 20 ธ.ค. 2569 เป้าของ Club จะเปลี่ยนเป็น 📆 อย่างน้อย 3 ครั้ง/สัปดาห์",
    );
  });

  it("says the pending goal was cancelled and what the goal stays", async () => {
    const texts = await textsOf([
      eventItem(2, "goal_canceled", {
        actor: me,
        goal: { type: "weekly", target: 3, effectiveFrom: null },
      }),
      eventItem(1, "goal_pending", {
        goal: { type: "daily", target: 1, effectiveFrom: "2026-11-29" },
      }),
    ]);
    expect(texts[0]).toContain("มายด์ (คุณ) ยกเลิกเป้าใหม่ เป้ายังเป็น อย่างน้อย 3 ครั้ง/สัปดาห์ เหมือนเดิม");
    // The earlier "จะเปลี่ยนเป็น…" item stays.
    expect(texts[1]).toContain("จะเปลี่ยนเป็น ☀️ ทุกวัน");
  });

  it("shows ออกจาก Club แล้ว on a left member's join item but not on the item that says they left", async () => {
    const left = { id: "u1", displayName: "บอส", avatarUrl: null, isMe: false, hasLeft: true };
    const texts = await textsOf([
      eventItem(3, "member_left", { actor: left }),
      eventItem(2, "member_removed", { actor: left }),
      eventItem(1, "member_joined", { actor: left }),
    ]);
    expect(texts[0]).not.toContain("ออกจาก Club แล้ว");
    expect(texts[1]).not.toContain("ออกจาก Club แล้ว");
    expect(texts[2]).toContain("ออกจาก Club แล้ว");
  });

  it("is not empty when a club only has events, and skips types it does not know", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(
      page([eventItem(2, "reaction"), eventItem(1, "member_joined")]),
    );
    renderFeed();
    await screen.findByText(/เข้าร่วม Club/);
    expect(names()).toEqual(["1"]);
    expect(screen.queryByText("ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!")).toBeNull();
  });
});
