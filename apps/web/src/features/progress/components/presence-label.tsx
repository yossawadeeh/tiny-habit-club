import type { MemberPresence } from "@/hooks/use-club-presence";
import { formatLastSeenThai } from "@/lib/thai-date";

export interface PresenceLabelProps {
  presence: MemberPresence;
  now: Date;
}

/**
 * "🟢 ออนไลน์", or "ออนไลน์ล่าสุด 15 นาทีที่แล้ว" from when their last tab
 * closed (US-11.1 AC5, Look D club.dc.html); nothing when never seen.
 */
export function PresenceLabel({ presence, now }: PresenceLabelProps) {
  if (presence.online) {
    return (
      <span className="shrink-0 text-[11px] font-bold whitespace-nowrap text-success-ink">
        <span aria-hidden="true">🟢 </span>ออนไลน์
      </span>
    );
  }
  if (!presence.lastSeenAt) return null;
  const at = new Date(presence.lastSeenAt);
  return (
    <span className="shrink-0 text-[11px] whitespace-nowrap text-muted">
      ออนไลน์ล่าสุด <time dateTime={presence.lastSeenAt}>{formatLastSeenThai(at, now)}</time>
    </span>
  );
}
