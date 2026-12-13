import { api } from "@/service/api";
import type { ItemEnvelope } from "@/service/envelope";
import type { CheckIn } from "@/types/check-in";

export interface TodayCheckIn {
  /** The server's today (BR-T), "YYYY-MM-DD". */
  today: string;
  checkIn: CheckIn | null;
}

const base = (clubId: string) => `/clubs/${encodeURIComponent(clubId)}/check-ins`;

export async function getTodayCheckIn(clubId: string): Promise<TodayCheckIn> {
  const res = await api.get<ItemEnvelope<TodayCheckIn>>(`${base(clubId)}/today`);
  return res.data.data.item;
}

/** Checking in again on the same day returns the existing check-in (US-6.1 AC2). */
export async function createCheckIn(
  clubId: string,
  input: { date: string; message: string },
): Promise<CheckIn> {
  const res = await api.post<ItemEnvelope<CheckIn>>(base(clubId), input);
  return res.data.data.item;
}

export async function editCheckInMessage(
  clubId: string,
  checkInId: string,
  message: string,
): Promise<CheckIn> {
  const res = await api.patch<ItemEnvelope<CheckIn>>(
    `${base(clubId)}/${encodeURIComponent(checkInId)}`,
    { message },
  );
  return res.data.data.item;
}

export async function cancelCheckIn(clubId: string, checkInId: string): Promise<void> {
  await api.delete(`${base(clubId)}/${encodeURIComponent(checkInId)}`);
}
