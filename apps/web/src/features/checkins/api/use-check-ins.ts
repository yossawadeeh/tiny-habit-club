import { useMutation, useQuery } from "@tanstack/react-query";
import {
  cancelCheckIn,
  createCheckIn,
  editCheckInMessage,
  getTodayCheckIn,
  type CreateCheckInInput,
} from "./checkins-api";

export const checkInKeys = {
  all: ["check-ins"] as const,
  day: (clubId: string) => [...checkInKeys.all, "day", clubId] as const,
};

/**
 * Today and yesterday for the backdate offer in my calendar. Refetched on focus and every
 * minute so the offer goes away soon after the backdate window ends (BR-C3).
 */
export function useCheckInDay(clubId: string) {
  return useQuery({
    queryKey: checkInKeys.day(clubId),
    queryFn: () => getTodayCheckIn(clubId),
    staleTime: 60_000,
    refetchInterval: 60_000,
    refetchOnWindowFocus: true,
  });
}

/**
 * The sheet asks the server for "today" each time it opens (not cached), so a
 * page left open past midnight still checks in on the right day (E2, E19).
 */
export function useTodayCheckIn(clubId: string) {
  return useMutation({ mutationFn: () => getTodayCheckIn(clubId) });
}

export function useCreateCheckIn(clubId: string) {
  return useMutation({
    mutationFn: (input: CreateCheckInInput) => createCheckIn(clubId, input),
  });
}

export function useEditCheckInMessage(clubId: string, checkInId: string) {
  return useMutation({
    mutationFn: (message: string) => editCheckInMessage(clubId, checkInId, message),
  });
}

export function useCancelCheckIn(clubId: string, checkInId: string) {
  return useMutation({ mutationFn: () => cancelCheckIn(clubId, checkInId) });
}
