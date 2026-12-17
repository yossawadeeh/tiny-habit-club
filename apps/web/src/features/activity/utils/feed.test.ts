import { describe, expect, it } from "vitest";
import type { Activity } from "../api/activity-api";
import { activityIdOf, feedItems, removeActivity, upsertActivity, type Feed } from "./feed";

const item = (id: number, message: string | null = null): Activity => ({
  id: String(id),
  type: "checkin",
  createdAt: "2026-11-25T06:58:00+07:00",
  actor: { id: "u1", displayName: "แฟน", avatarUrl: null, isMe: false, hasLeft: false },
  checkIn: {
    id: `ci${String(id)}`,
    date: "2026-11-25",
    message,
    isBackdated: false,
    hasPhoto: false,
    editedAt: null,
    createdAt: "2026-11-25T06:58:00+07:00",
  },
  changedFields: [],
  goal: null,
});

const feed = (...pages: { ids: number[]; next: string | null }[]): Feed => ({
  pages: pages.map((p) => ({ items: p.ids.map((id) => item(id)), nextBefore: p.next })),
  pageParams: pages.map((_, i) => (i === 0 ? undefined : String(i))),
});

const ids = (data: Feed | undefined) => feedItems(data).map((a) => a.id);

describe("upsertActivity", () => {
  it("puts a new item on top", () => {
    const out = upsertActivity(feed({ ids: [5, 4], next: null }), item(6), { insert: true });
    expect(ids(out)).toEqual(["6", "5", "4"]);
  });

  it("does not add an item twice (the stream and a page can both bring it)", () => {
    const data = feed({ ids: [6, 5, 4], next: null });
    expect(ids(upsertActivity(data, item(6), { insert: true }))).toEqual(["6", "5", "4"]);
  });

  it("keeps id order when events arrive out of order", () => {
    const out = upsertActivity(feed({ ids: [9, 5], next: null }), item(7), { insert: true });
    expect(ids(out)).toEqual(["9", "7", "5"]);
  });

  it("orders ids as numbers, not text", () => {
    const out = upsertActivity(feed({ ids: [9], next: null }), item(10), { insert: true });
    expect(ids(out)).toEqual(["10", "9"]);
  });

  it("replaces an item in place with its new message", () => {
    const data = feed({ ids: [6, 5], next: "5" }, { ids: [4, 3], next: null });
    const out = upsertActivity(data, item(4, "แก้แล้ว"), { insert: false });
    expect(ids(out)).toEqual(["6", "5", "4", "3"]);
    expect(out?.pages[1]?.items[0]?.checkIn?.message).toBe("แก้แล้ว");
  });

  it("leaves out an update of an item not loaded yet", () => {
    const data = feed({ ids: [6, 5], next: "5" });
    expect(upsertActivity(data, item(2, "x"), { insert: false })).toBe(data);
  });

  it("leaves out a new item older than every loaded one while older pages are still to load", () => {
    const data = feed({ ids: [6, 5], next: "5" });
    expect(ids(upsertActivity(data, item(2), { insert: true }))).toEqual(["6", "5"]);
  });

  it("adds an older item at the end once every page is loaded", () => {
    const out = upsertActivity(feed({ ids: [6, 5], next: null }), item(2), { insert: true });
    expect(ids(out)).toEqual(["6", "5", "2"]);
  });

  it("adds to an empty feed", () => {
    expect(ids(upsertActivity(feed({ ids: [], next: null }), item(1), { insert: true }))).toEqual([
      "1",
    ]);
  });

  it("keeps the cursor of each page", () => {
    const data = feed({ ids: [6, 5], next: "5" }, { ids: [4], next: null });
    const out = upsertActivity(data, item(7), { insert: true });
    expect(out?.pages.map((p) => p.nextBefore)).toEqual(["5", null]);
    expect(out?.pageParams).toEqual(data.pageParams);
  });
});

describe("removeActivity", () => {
  it("takes the item out of whichever page has it", () => {
    const data = feed({ ids: [6, 5], next: "5" }, { ids: [4, 3], next: null });
    expect(ids(removeActivity(data, "4"))).toEqual(["6", "5", "3"]);
  });

  it("does nothing for an item that is not there", () => {
    const data = feed({ ids: [6], next: null });
    expect(removeActivity(data, "9")).toBe(data);
  });
});

describe("feedItems", () => {
  it("lists every page in order without duplicates", () => {
    const data = feed({ ids: [6, 5], next: "5" }, { ids: [5, 4], next: null });
    expect(ids(data)).toEqual(["6", "5", "4"]);
    expect(feedItems(undefined)).toEqual([]);
  });
});

describe("activityIdOf", () => {
  it("reads activityId from a stream event's data", () => {
    expect(activityIdOf({ checkInId: "c", activityId: "12" })).toBe("12");
    expect(activityIdOf({ checkInId: "c" })).toBeUndefined();
    expect(activityIdOf({ activityId: 12 })).toBeUndefined();
    expect(activityIdOf("x")).toBeUndefined();
    expect(activityIdOf(null)).toBeUndefined();
  });
});
