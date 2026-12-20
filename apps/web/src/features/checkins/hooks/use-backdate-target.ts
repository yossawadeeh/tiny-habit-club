import { useCheckInDay } from "../api/use-check-ins";

/**
 * The day my calendar may offer "✓ Check-in ย้อนหลัง" for (PRD 6.2, [C #63]):
 * yesterday while it has no check-in and the server says it can still be
 * backdated (not before the club started or I joined, until the end of today:
 * BR-C2, BR-C3). `null` otherwise. Refetched each minute, so the offer goes
 * soon after midnight.
 */
export function useBackdateTarget(clubId: string): string | null {
  const { data } = useCheckInDay(clubId);
  if (!data) return null;
  const { date, canBackdate, checkIn } = data.yesterday;
  return canBackdate && !checkIn ? date : null;
}
