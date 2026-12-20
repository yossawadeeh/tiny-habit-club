import type { MemberPresence } from "@/hooks/use-club-presence";
import { formatLastSeenThai } from "@/lib/thai-date";

export interface PresenceLabelProps {
  presence: MemberPresence;
  now: Date;
}

/**
 * Nothing while online (the avatar dot shows it), else "ออนไลน์ล่าสุด 15 นาทีที่แล้ว" from when their last tab
 * closed (US-11.1 AC5, Look D club.dc.html); nothing when never seen.
 */
export function PresenceLabel({ presence, now }: PresenceLabelProps) {
  // Online: the green dot on the avatar says it (no text after the name).
  if (presence.online) return null;
  if (!presence.lastSeenAt) return null;
  const at = new Date(presence.lastSeenAt);
  return (
    <span className="max-w-full truncate text-fine text-muted">
      ออนไลน์ล่าสุด <time dateTime={presence.lastSeenAt}>{formatLastSeenThai(at, now)}</time>
    </span>
  );
}
