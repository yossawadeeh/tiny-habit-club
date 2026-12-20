import { IMAGE_UPLOAD_TIMEOUT_MS } from "@/lib/image-upload";
import { api } from "@/service/api";
import type { ItemEnvelope } from "@/service/envelope";
import type { CheckIn } from "@/types/check-in";

export interface TodayCheckIn {
  /** The server's today (BR-T), "YYYY-MM-DD". */
  today: string;
  checkIn: CheckIn | null;
  /** Drives the backdate offer in my calendar (PRD 6.2, [C #63]). */
  yesterday: {
    date: string;
    /** Yesterday is on or after the club's start and my latest join (US-6.2 AC2). */
    canBackdate: boolean;
    checkIn: CheckIn | null;
  };
}

const base = (clubId: string) => `/clubs/${encodeURIComponent(clubId)}/check-ins`;

export async function getTodayCheckIn(clubId: string): Promise<TodayCheckIn> {
  const res = await api.get<ItemEnvelope<TodayCheckIn>>(`${base(clubId)}/today`);
  return res.data.data.item;
}

export interface CreateCheckInInput {
  date: string;
  message: string;
  /** A photo uploaded with uploadCheckInPhoto (ADR 0004). */
  fileId?: string;
}

/** Checking in again on the same day returns the existing check-in (US-6.1 AC2). */
export async function createCheckIn(clubId: string, input: CreateCheckInInput): Promise<CheckIn> {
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

/**
 * Uploads a check-in photo before checking in (ADR 0004). The server checks
 * the type from its content, shrinks it and strips EXIF/GPS.
 */
export async function uploadCheckInPhoto(
  file: File,
  signal?: AbortSignal,
): Promise<{ id: string }> {
  const form = new FormData();
  form.append("purpose", "checkin");
  form.append("file", file);
  // Phones on slow networks need longer than the default 10 seconds.
  const res = await api.post<ItemEnvelope<{ id: string }>>("/files", form, {
    timeout: IMAGE_UPLOAD_TIMEOUT_MS,
    signal,
  });
  return res.data.data.item;
}
