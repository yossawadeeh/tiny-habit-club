import type { MemberSummary } from "../api/progress-api";

/** "มายด์ (คุณ)" for me, as Look D's member rows. */
export function memberName(m: MemberSummary): string {
  return m.isMe ? `${m.displayName} (คุณ)` : m.displayName;
}
