// @vitest-environment jsdom
import { act, cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { ClubStreamListener } from "@/hooks/use-club-stream";
import { mockReducedMotion, renderWithProviders } from "@/test-utils";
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

let restore: (() => void) | undefined;
beforeEach(() => {
  streamListener = undefined;
});

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
  restore?.();
  restore = undefined;
});

const item = (id: string) => {
  const li = feedList().querySelector(`[data-activity-id="${id}"]`);
  if (!li) throw new Error(`no item ${id}`);
  return li;
};

describe("M2: a new Activity slides in with a highlight (PRD 7.1)", () => {
  it("animates a new item that arrives live, not the ones already there", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([activity(1)]));
    vi.mocked(activityApi.getActivity).mockResolvedValue(activity(2));
    renderFeed();
    await screen.findByText("คน1");
    expect(item("1").className).not.toContain("animate-slide-in");
    send("checkin.created", { checkInId: "ci2", activityId: "2" });
    await screen.findByText("คน2");
    expect(item("2").className).toContain("animate-slide-in");
    expect(item("1").className).not.toContain("animate-slide-in");
  });

  it("animates a new club event the same way", async () => {
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([activity(1)]));
    vi.mocked(activityApi.getActivity).mockResolvedValue(
      eventItem(2, "club_updated", { changedFields: ["name"] }),
    );
    renderFeed();
    await screen.findByText("คน1");
    send("club.updated", { memberId: "u2", activityId: "2" });
    await screen.findByText("คน2");
    expect(item("2").className).toContain("animate-slide-in");
  });

  it("does not animate older items loaded at the bottom", async () => {
    vi.mocked(activityApi.getActivities)
      .mockResolvedValueOnce(page([activity(5), activity(4)], "4"))
      .mockResolvedValueOnce(page([activity(3), activity(2)]));
    renderFeed();
    await screen.findByText("คน5");
    await userEvent.setup().click(screen.getByRole("button", { name: "ดูรายการเก่ากว่า" }));
    await screen.findByText("คน2");
    for (const id of ["5", "4", "3", "2"]) {
      expect(item(id).className).not.toContain("animate-slide-in");
    }
  });

  it("only shows the item, without motion, when the OS asks for less", async () => {
    restore = mockReducedMotion(true);
    vi.mocked(activityApi.getActivities).mockResolvedValue(page([activity(1)]));
    vi.mocked(activityApi.getActivity).mockResolvedValue(activity(2));
    renderFeed();
    await screen.findByText("คน1");
    send("checkin.created", { checkInId: "ci2", activityId: "2" });
    await screen.findByText("คน2");
    expect(item("2").className).not.toContain("animate-slide-in");
  });

  it("does not animate what a resync or reload brings (only live arrivals do)", async () => {
    vi.mocked(activityApi.getActivities)
      .mockResolvedValueOnce(page([activity(1)]))
      .mockResolvedValueOnce(page([activity(2), activity(1)]));
    renderFeed();
    await screen.findByText("คน1");
    act(() => {
      streamListener?.({ kind: "resync" });
    });
    await screen.findByText("คน2");
    expect(item("2").className).not.toContain("animate-slide-in");
  });
});
