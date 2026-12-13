import { useQuery } from "@tanstack/react-query";
import { getClubProgress } from "./progress-api";

export const progressKeys = {
  all: ["progress"] as const,
  club: (clubId: string) => [...progressKeys.all, "club", clubId] as const,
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
