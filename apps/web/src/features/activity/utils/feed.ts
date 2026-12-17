import type { InfiniteData } from "@tanstack/react-query";
import type { Activity, ActivityPage, ReactionGroup, ReactionMember } from "../api/activity-api";
import { REACTION_EMOJIS } from "./reactions";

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

/**
 * Takes a check-in's item and the reaction items about the check-in out of
 * the feed: cancelling it takes its reactions with it (E10, US-6.3 AC2).
 * itemId is the check-in's item (the stream event's activityId), if known.
 */
export function removeCheckInActivities(
  data: Feed | undefined,
  itemId: string | undefined,
  checkInId: string,
): Feed | undefined {
  if (!data) return data;
  const gone = (a: Activity) =>
    a.id === itemId ||
    a.checkIn?.id === checkInId ||
    (a.type === "reaction" && a.reaction?.checkInId === checkInId);
  if (!data.pages.some((p) => p.items.some(gone))) return data;
  return {
    ...data,
    pages: data.pages.map((p) => ({ ...p, items: p.items.filter((a) => !gone(a)) })),
  };
}

/**
 * My reaction to a check-in as the screen shows it before the server answers:
 * mine leaves the group of my old emoji (a group that empties goes) and joins
 * the new one (null = taken back). Groups stay in the order 🔥 👏 💪 ❤️ 🎉.
 * The server's answer replaces this when it arrives.
 */
export function applyMyReaction(
  data: Feed | undefined,
  checkInId: string,
  emoji: string | null,
  me: ReactionMember,
): Feed | undefined {
  if (!data) return data;
  const change = (a: Activity): Activity => {
    if (a.checkIn?.id !== checkInId) return a;
    const groups: ReactionGroup[] = a.reactions
      .map((g) => ({ ...g, members: g.members.filter((m) => !m.isMe && m.id !== me.id) }))
      .filter((g) => g.members.length > 0);
    if (emoji !== null) {
      const at = groups.findIndex((g) => g.emoji === emoji);
      const mine = { ...me, isMe: true };
      if (at >= 0) {
        groups[at] = { ...groups[at], members: [...groups[at].members, mine] };
      } else {
        groups.push({ emoji, count: 1, members: [mine] });
      }
    }
    const order = (e: string) => REACTION_EMOJIS.indexOf(e as (typeof REACTION_EMOJIS)[number]);
    groups.sort((x, y) => order(x.emoji) - order(y.emoji));
    return {
      ...a,
      reactions: groups.map((g) => ({ ...g, count: g.members.length })),
      myReaction: emoji,
    };
  };
  return { ...data, pages: data.pages.map((p) => ({ ...p, items: p.items.map(change) })) };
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

/** A string field of a stream event's data (an id), if it has one. */
export function streamIdOf(data: unknown, field: string): string | undefined {
  if (typeof data !== "object" || data === null || !(field in data)) return undefined;
  const value = (data as Record<string, unknown>)[field];
  return typeof value === "string" ? value : undefined;
}

/**
 * The activityId of a stream event (tasks 021, 022, 023), if it has one: the
 * item of a checkin.*, club.updated or reaction.* event.
 */
export function activityIdOf(data: unknown): string | undefined {
  return streamIdOf(data, "activityId");
}
