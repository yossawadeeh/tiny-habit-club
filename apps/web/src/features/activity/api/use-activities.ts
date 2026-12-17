import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback, useRef } from "react";
import { useClubStreamEvents, type ClubStreamSignal } from "@/hooks/use-club-stream";
import { toApiError } from "@/service/api-error";
import { activityIdOf, removeActivity, upsertActivity, type Feed } from "../utils/feed";
import { getActivities, getActivity } from "./activity-api";

export const activityKeys = {
  all: ["activities"] as const,
  feed: (clubId: string) => [...activityKeys.all, "feed", clubId] as const,
};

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
 * on top or in place, checkin.deleted drops it, all de-duplicated by id;
 * member.joined, member.left and member.removed reload the feed. Events are handled
 * one at a time in stream order, so a later fetch never brings back an older
 * state. While the feed is (re)loading, or without an activityId, the feed is
 * reloaded instead: that load already sees the change. reset and a fresh
 * connection reload the feed too, so after a refresh it is the same.
 */
export function useActivityLiveUpdates(clubId: string): void {
  const qc = useQueryClient();
  const queue = useRef<Promise<void>>(Promise.resolve());

  const listener = useCallback(
    (signal: ClubStreamSignal) => {
      const key = activityKeys.feed(clubId);
      // A load already in flight may have read the database before this
      // change: cancel it and load again (invalidating alone would join it
      // while the feed has no data yet).
      const reload = async () => {
        await qc.cancelQueries({ queryKey: key });
        await qc.invalidateQueries({ queryKey: key });
      };
      // A load that started meanwhile (an older page, a refetch) builds on
      // the pages it started from and would overwrite this change when it
      // lands: load again instead, which already sees it.
      const set = async (change: (d: Feed | undefined) => Feed | undefined) => {
        if (qc.getQueryState(key)?.fetchStatus === "fetching") {
          await reload();
          return;
        }
        qc.setQueryData<Feed>(key, change);
      };
      const run = (task: () => Promise<unknown>) => {
        queue.current = queue.current.then(task).then(
          () => undefined,
          () => undefined,
        );
      };

      if (signal.kind === "resync" || MEMBER_EVENTS.has(signal.message.type)) {
        run(reload);
        return;
      }
      const { type, data } = signal.message;
      if (!isItemEvent(type)) return;
      const id = activityIdOf(data);
      run(async () => {
        const state = qc.getQueryState(key);
        if (id === undefined || state?.data === undefined || state.fetchStatus === "fetching") {
          await reload();
          return;
        }
        if (type === "checkin.deleted") {
          await set((d) => removeActivity(d, id));
          return;
        }
        let item;
        try {
          item = await getActivity(clubId, id);
        } catch (err) {
          // Gone already (cancelled right after): nothing to show.
          if (toApiError(err).code === "ACTIVITY_NOT_FOUND")
            await set((d) => removeActivity(d, id));
          else await reload();
          return;
        }
        await set((d) => upsertActivity(d, item, { insert: type !== "checkin.updated" }));
      });
    },
    [qc, clubId],
  );
  useClubStreamEvents(clubId, listener);
}
