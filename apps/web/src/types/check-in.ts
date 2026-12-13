/** A check-in as the API returns it (F6). `date` is a calendar day in Bangkok. */
export interface CheckIn {
  id: string;
  date: string;
  message: string | null;
  isBackdated: boolean;
  /** The photo is served by checkInPhotoUrl in lib/check-in-photo (members only, ADR 0004). */
  hasPhoto: boolean;
  /** Set once the message was changed ("แก้ไขแล้ว", US-6.1 AC1.4). */
  editedAt: string | null;
  createdAt: string;
}
