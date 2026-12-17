import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useRef } from "react";
import { useToast } from "@/components/toast";
import { applyMyReaction, type Feed } from "../utils/feed";
import type { ReactionMember } from "./activity-api";
import { feedSync, pendingReactions } from "./feed-sync";
import { removeReaction, setReaction } from "./reaction-api";

/** A check-in item of the feed: what a reaction is about. */
export interface ReactionTarget {
  /** The feed item that shows the check-in. */
  activityId: string;
  checkInId: string;
}

/**
 * Giving, changing and taking back my reaction (US-8.1 AC3). The screen
 * changes at once (optimistic); the request goes after any earlier one for
 * the same check-in, so quick taps arrive in order. When it is answered, or
 * fails, the check-in's item is fetched again and that, the server's result,
 * replaces what was shown: the rolled-back state on a failure, and the
 * counts with the other members' reactions on success. emoji null takes it back.
 */
export function useReact(clubId: string, me: Pick<ReactionMember, "id" | "displayName">) {
  const qc = useQueryClient();
  const toast = useToast();
  const lastRequest = useRef(new Map<string, Promise<void>>());
  const meRef = useRef(me);
  meRef.current = me;

  return useCallback(
    (target: ReactionTarget, emoji: string | null) => {
      const sync = feedSync(qc, clubId);
      const { activityId, checkInId } = target;
      const mine: ReactionMember = { ...meRef.current, isMe: true };
      qc.setQueryData<Feed>(sync.key, (d) => applyMyReaction(d, checkInId, emoji, mine));
      // While a request of mine is on its way the stream must not put an older
      // answer over this tap: the fetch after the last request covers it.
      const inFlight = pendingReactions(qc, clubId);
      inFlight.add(checkInId);

      const request = () =>
        emoji === null ? removeReaction(clubId, checkInId) : setReaction(clubId, checkInId, emoji);
      const next = (lastRequest.current.get(checkInId) ?? Promise.resolve())
        .then(request)
        .then(
          () => undefined,
          () => {
            toast.show("ทำรายการไม่สำเร็จ · ลองใหม่", "error");
          },
        )
        .then(() => {
          // Only the last request of a burst replaces what is shown, or an
          // earlier answer would undo a tap that is still on its way.
          if (lastRequest.current.get(checkInId) === next) {
            lastRequest.current.delete(checkInId);
            sync.run(async () => {
              // Taken off in the queue, after the stream events that came before it.
              inFlight.delete(checkInId);
              await sync.fetchItem(activityId, { insert: false });
            });
          }
        });
      lastRequest.current.set(checkInId, next);
    },
    [qc, clubId, toast],
  );
}
