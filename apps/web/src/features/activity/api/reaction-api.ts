import { api } from "@/service/api";
import type { ItemEnvelope } from "@/service/envelope";
import type { ReactionSummary } from "./activity-api";

const reactionUrl = (clubId: string, checkInId: string) =>
  `/clubs/${encodeURIComponent(clubId)}/check-ins/${encodeURIComponent(checkInId)}/reaction`;

/** Sets or changes my reaction to a check-in (BR-R); returns the check-in's reactions. */
export async function setReaction(
  clubId: string,
  checkInId: string,
  emoji: string,
): Promise<ReactionSummary> {
  const res = await api.put<ItemEnvelope<ReactionSummary>>(reactionUrl(clubId, checkInId), {
    emoji,
  });
  return res.data.data.item;
}

/** Takes my reaction back; nothing to take back is not an error. */
export async function removeReaction(clubId: string, checkInId: string): Promise<ReactionSummary> {
  const res = await api.delete<ItemEnvelope<ReactionSummary>>(reactionUrl(clubId, checkInId));
  return res.data.data.item;
}
