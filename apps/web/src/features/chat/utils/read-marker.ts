/**
 * The last chat message seq I have read in a club, on this device (US-10.1
 * AC12, [C #65]): the 💬 button's red dot counts others' messages after it.
 * Private to this browser: no server, no read receipts (AC10.1). Kept in
 * localStorage per user and club, so it survives a reload, a logout (which
 * only clears the tab's drafts in sessionStorage) and another user on the
 * same browser has their own. Where storage is blocked (private mode, quota)
 * it lives in memory for this page; when only writing is blocked, loading
 * takes the higher of the stored one and the one in memory.
 */
const memory = new Map<string, number>();

export function readMarkerKey(userId: string, clubId: string): string {
  return `thc:chat-read:${userId}:${clubId}`;
}

/** The stored marker, or null the first time on this device. */
export function loadReadMarker(userId: string, clubId: string): number | null {
  const key = readMarkerKey(userId, clubId);
  const kept = memory.get(key) ?? null;
  let raw: string | null = null;
  try {
    raw = localStorage.getItem(key);
  } catch {
    return kept;
  }
  const n = raw === null ? NaN : Number(raw);
  const stored = Number.isInteger(n) && n >= 0 ? n : null;
  if (stored === null) return kept;
  return kept === null ? stored : Math.max(stored, kept);
}

/** Tests only: forget what was kept in memory (it lasts as long as the page). */
export function forgetReadMarkersInMemory(): void {
  memory.clear();
}

/** Moves the marker up to seq (never down); returns the marker now. */
export function saveReadMarker(userId: string, clubId: string, seq: number): number {
  const key = readMarkerKey(userId, clubId);
  const next = Math.max(seq, loadReadMarker(userId, clubId) ?? 0);
  try {
    localStorage.setItem(key, String(next));
  } catch {
    // Storage blocked or full: memory keeps it for this page.
    memory.set(key, next);
  }
  return next;
}
