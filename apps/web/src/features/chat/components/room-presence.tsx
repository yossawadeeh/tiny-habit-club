import { useClubPresence } from "@/hooks/use-club-presence";
import { presenceText } from "../utils/presence";

export interface RoomPresenceProps {
  clubId: string;
  members?: readonly { id: string; displayName: string }[];
  /** Me, found by id (not by name): "คุณ", first ([C #65]). */
  meId?: string;
}

/**
 * "🟢 คุณ, ต้น, แฟน อยู่ในห้อง" in the chat room's header (US-11.1, Look D
 * club.dc.html). Members who are online now from the club's presence (no
 * request of its own): me as "คุณ" first, then the others in the members'
 * order; nothing while nobody is, or before the members are known.
 */
export function RoomPresence({ clubId, members, meId }: RoomPresenceProps) {
  const presence = useClubPresence(clubId);
  const online = (members ?? []).filter((m) => presence.members.get(m.id)?.online === true);
  const text = presenceText(
    online.filter((m) => m.id !== meId).map((m) => m.displayName),
    online.some((m) => m.id === meId),
  );
  if (text === null) return null;
  return (
    <span
      data-testid="chat-presence"
      role="status"
      className="min-w-0 truncate text-note text-muted"
    >
      <span aria-hidden="true">🟢 </span>
      {text}
    </span>
  );
}
