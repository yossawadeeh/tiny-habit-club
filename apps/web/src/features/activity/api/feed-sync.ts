import type { QueryClient } from "@tanstack/react-query";
import { toApiError } from "@/service/api-error";
import { removeActivity, upsertActivity, type Feed } from "../utils/feed";
import { getActivity } from "./activity-api";
import { activityKeys } from "./activity-keys";

// One chain of work per club and query client: stream events and the
// answers to my own reactions are handled one at a time, in order, so a
// later fetch never brings back an older state (task 021).
const chains = new WeakMap<QueryClient, Map<string, Promise<void>>>();

// Check-ins whose reaction of mine is still on its way, per club: what the
// stream says about their counts is left to the fetch that follows my last tap.
const pending = new WeakMap<QueryClient, Map<string, Set<string>>>();

// Items that came in live from the stream, per club: only these slide in (M2).
// Items a reload, resync or older page brings are not news to animate.
const live = new WeakMap<QueryClient, Map<string, Set<string>>>();

/** Ids of the club's items that arrived live from the stream. */
export function liveArrivals(qc: QueryClient, clubId: string): Set<string> {
  let byClub = live.get(qc);
  if (!byClub) {
    byClub = new Map();
    live.set(qc, byClub);
  }
  let set = byClub.get(clubId);
  if (!set) {
    set = new Set();
    byClub.set(clubId, set);
  }
  return set;
}

/** The check-ins of a club that have a reaction request of mine in flight. */
export function pendingReactions(qc: QueryClient, clubId: string): Set<string> {
  let byClub = pending.get(qc);
  if (!byClub) {
    byClub = new Map();
    pending.set(qc, byClub);
  }
  let set = byClub.get(clubId);
  if (!set) {
    set = new Set();
    byClub.set(clubId, set);
  }
  return set;
}

/**
 * How the loaded feed of a club is kept in step with the server: shared by
 * the stream listener and my own reactions, so both go through the same
 * queue. Data always comes from the API; events only say what to fetch.
 */
export function feedSync(qc: QueryClient, clubId: string) {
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

  /** Queues task after the earlier ones of this club. */
  const run = (task: () => Promise<unknown>) => {
    let byClub = chains.get(qc);
    if (!byClub) {
      byClub = new Map();
      chains.set(qc, byClub);
    }
    byClub.set(
      clubId,
      (byClub.get(clubId) ?? Promise.resolve()).then(task).then(
        () => undefined,
        () => undefined,
      ),
    );
  };

  /** The feed has data and no load is running: items can be put in place. */
  const canPatch = () => {
    const state = qc.getQueryState(key);
    return state?.data !== undefined && state.fetchStatus !== "fetching";
  };

  /**
   * Fetches an item as it is now and puts it in the feed: replaced where it
   * is, or with insert also placed in id order. Gone already (a cancelled
   * check-in): taken out. Anything else: the feed reloads.
   */
  const fetchItem = async (id: string, { insert }: { insert: boolean }) => {
    let item;
    try {
      item = await getActivity(clubId, id);
    } catch (err) {
      if (toApiError(err).code === "ACTIVITY_NOT_FOUND") await set((d) => removeActivity(d, id));
      else await reload();
      return;
    }
    if (insert) liveArrivals(qc, clubId).add(item.id);
    await set((d) => upsertActivity(d, item, { insert }));
  };

  return { key, reload, set, run, canPatch, fetchItem };
}
