import { useQuery } from "@tanstack/react-query";
import { api } from "@/service/api";
import type { ItemEnvelope } from "@/service/envelope";

export const serverTodayKey = ["server-today"] as const;

export async function getServerToday(): Promise<string> {
  const res = await api.get<ItemEnvelope<{ today: string }>>("/today");
  return res.data.data.item.today;
}

/**
 * Today's date from the server ("YYYY-MM-DD", BR-T): screens never work out
 * "today" from the device clock. Refreshed when the window regains focus, so a
 * page left open past midnight catches up (E2).
 */
export function useServerToday() {
  return useQuery({
    queryKey: serverTodayKey,
    queryFn: getServerToday,
    staleTime: 60_000,
    refetchOnWindowFocus: true,
  });
}
