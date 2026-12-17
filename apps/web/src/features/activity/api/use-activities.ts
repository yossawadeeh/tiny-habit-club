import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { useClubStreamEvents, type ClubStreamSignal } from "@/hooks/use-club-stream";
import { activityIdOf, removeActivity, removeCheckInActivities, streamIdOf } from "../utils/feed";
import { getActivities } from "./activity-api";
import { activityKeys } from "./activity-keys";
import { feedSync, pendingReactions } from "./feed-sync";

/** The club's feed, 30 a page newest first; fetchNextPage loads older ones (US-9.1 AC2). */
export function useActivityFeed(clubId: string) {
  return useInfiniteQuery({
    queryKey: activityKeys.feed(clubId),
    queryFn: ({ pageParam, signal }) => getActivities(clubId, pageParam, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.nextBefore ?? undefined,
  });
}

/**
 * Members came or went: the feed reloads, since the "ออกจาก Club แล้ว" chip on
 * their other items changes with it (US-5.1 AC4): it appears when they leave
 * or are removed and clears when they join again (E13).
 */
const MEMBER_EVENTS = new Set(["member.joined", "member.left", "member.removed"]);

/** Events that name a feed item (activityId) to fetch and show: check-ins and club changes (task 022). */
const isItemEvent = (type: string) => type.startsWith("checkin.") || type === "club.updated";

/**
 * Keeps the loaded feed in step with the club's stream (US-9.1 AC3). Events
 * only say what changed; the items come from the API: checkin.created,
 * checkin.updated and club.updated fetch the item by its activityId and put it
 * on top or in place, checkin.deleted drops it and the reactions to it, all
 * de-duplicated by id; reaction.set and reaction.deleted (task 023) add, edit
 * or drop the reaction's item and fetch the check-in's item again, whose
 * counts changed; member.joined, member.left and member.removed reload the
 * feed. Events are handled one at a time in stream order, so a later fetch
 * never brings back an older state. While the feed is (re)loading, or without
 * an activityId, the feed is reloaded instead: that load already sees the
 * change. reset and a fresh connection reload the feed too, so after a refresh
 * it is the same.
 */
export function useActivityLiveUpdates(clubId: string): void {
  const qc = useQueryClient();

  const listener = useCallback(
    (signal: ClubStreamSignal) => {
      const sync = feedSync(qc, clubId);
      if (signal.kind === "resync" || MEMBER_EVENTS.has(signal.message.type)) {
        sync.run(sync.reload);
        return;
      }
      const { type, data } = signal.message;
      const id = activityIdOf(data);

      if (type === "reaction.set" || type === "reaction.deleted") {
        // The reaction's own item (none for a reaction to one's own check-in),
        // and the check-in's item, whose counts and names changed.
        const checkInItem = streamIdOf(data, "checkInActivityId");
        const checkInId = streamIdOf(data, "checkInId");
        sync.run(async () => {
          if (!sync.canPatch()) {
            await sync.reload();
            return;
          }
          if (id !== undefined) {
            if (type === "reaction.deleted") await sync.set((d) => removeActivity(d, id));
            else await sync.fetchItem(id, { insert: true });
          }
          // A reaction of mine on this check-in is still on its way (a quick
          // 🔥 then 💪): this answer may be older than my last tap, and the fetch
          // after my last request shows everything, so leave the counts to it.
          const mineOnItsWay =
            checkInId !== undefined && pendingReactions(qc, clubId).has(checkInId);
          if (checkInItem !== undefined && !mineOnItsWay) {
            await sync.fetchItem(checkInItem, { insert: false });
          }
        });
        return;
      }

      if (!isItemEvent(type)) return;
      sync.run(async () => {
        if (id === undefined || !sync.canPatch()) {
          await sync.reload();
          return;
        }
        if (type === "checkin.deleted") {
          const checkInId = streamIdOf(data, "checkInId");
          await sync.set((d) =>
            checkInId === undefined
              ? removeActivity(d, id)
              : removeCheckInActivities(d, id, checkInId),
          );
          return;
        }
        await sync.fetchItem(id, { insert: type !== "checkin.updated" });
      });
    },
    [qc, clubId],
  );
  useClubStreamEvents(clubId, listener);
}
