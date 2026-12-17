import type { InfiniteData } from "@tanstack/react-query";
import type { Activity, ActivityPage } from "../api/activity-api";

/** The feed's cached pages (useActivityFeed). */
export type Feed = InfiniteData<ActivityPage>;

/** Items of every loaded page, newest first; an id seen twice is kept once. */
export function feedItems(data: Feed | undefined): Activity[] {
  const seen = new Set<string>();
  const out: Activity[] = [];
  for (const p of data?.pages ?? []) {
    for (const a of p.items) {
      if (seen.has(a.id)) continue;
      seen.add(a.id);
      out.push(a);
    }
  }
  return out;
}

// Ids are numbers that grow with time within a club (the API's cursor).
const newer = (a: string, b: string) => Number(a) > Number(b);

/**
 * Puts item into the loaded feed by id: replaced where it is (an edit, US-6.1
 * AC1.4), or with insert at its place in id order (a new one goes on top).
 * Never added twice. An item older than everything loaded while older pages
 * are still to come is left for those pages; an update of an item not loaded
 * is dropped (the page brings it when loaded).
 */
export function upsertActivity(
  data: Feed | undefined,
  item: Activity,
  { insert }: { insert: boolean },
): Feed | undefined {
  if (!data) return data;
  const where = locate(data, item.id);
  if (where) {
    return withPage(data, where.page, (items) => items.map((a) => (a.id === item.id ? item : a)));
  }
  if (!insert) return data;
  for (let p = 0; p < data.pages.length; p++) {
    const i = data.pages[p]?.items.findIndex((a) => newer(item.id, a.id)) ?? -1;
    if (i >= 0)
      return withPage(data, p, (items) => [...items.slice(0, i), item, ...items.slice(i)]);
  }
  const last = data.pages.length - 1;
  if (last < 0 || data.pages[last]?.nextBefore) return data;
  return withPage(data, last, (items) => [...items, item]);
}

/** Takes the item out of the feed (a cancelled check-in leaves no trace, US-6.3 AC2). */
export function removeActivity(data: Feed | undefined, id: string): Feed | undefined {
  if (!data) return data;
  const where = locate(data, id);
  if (!where) return data;
  return withPage(data, where.page, (items) => items.filter((a) => a.id !== id));
}

function locate(data: Feed, id: string): { page: number } | undefined {
  const page = data.pages.findIndex((p) => p.items.some((a) => a.id === id));
  return page >= 0 ? { page } : undefined;
}

function withPage(data: Feed, index: number, change: (items: Activity[]) => Activity[]): Feed {
  return {
    ...data,
    pages: data.pages.map((p, i) => (i === index ? { ...p, items: change(p.items) } : p)),
  };
}

/** The activityId of a checkin.* or club.updated stream event (tasks 021, 022), if it has one. */
export function activityIdOf(data: unknown): string | undefined {
  if (typeof data !== "object" || data === null || !("activityId" in data)) return undefined;
  return typeof data.activityId === "string" ? data.activityId : undefined;
}
