import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { getClubProgress, getMemberHistory } from "./progress-api";

// Everything here sits under progressKeys.all, so the club page's refresh
// after a check-in, backdate or cancel covers the calendars too.
export const progressKeys = {
  all: ["progress"] as const,
  club: (clubId: string) => [...progressKeys.all, "club", clubId] as const,
  history: (clubId: string, memberId: string, month: string | null) =>
    [...progressKeys.all, "history", clubId, memberId, month ?? "current"] as const,
};

// Refetch when the tab comes back into view so a page left open catches up
// (other members' check-ins arrive in real time with F9, US-7.1 AC4).
export function useClubProgress(clubId: string) {
  return useQuery({
    queryKey: progressKeys.club(clubId),
    queryFn: () => getClubProgress(clubId),
    refetchOnWindowFocus: true,
  });
}

/**
 * A member's month in the history calendar; month null = this month on the
 * server. The previous month stays on screen while the next one loads.
 * everyMinute: refetch each minute (my own calendar).
 */
export function useMemberHistory(
  clubId: string,
  memberId: string,
  month: string | null,
  { everyMinute = false }: { everyMinute?: boolean } = {},
) {
  return useQuery({
    queryKey: progressKeys.history(clubId, memberId, month),
    queryFn: () => getMemberHistory(clubId, memberId, month ?? undefined),
    placeholderData: keepPreviousData,
    refetchOnWindowFocus: true,
    // My own calendar: "yesterday" (and its ยกเลิก, [C #42]) follows the
    // server's day soon after midnight, like the backdate offer in my calendar (BR-C4).
    refetchInterval: everyMinute ? 60_000 : false,
  });
}
