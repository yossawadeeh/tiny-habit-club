/** The five reactions in the order the picker and the chips list them (US-8.1 AC2). */
export const REACTION_EMOJIS = ["🔥", "👏", "💪", "❤️", "🎉"] as const;

/** Spoken name of each, for the picker's buttons (Look D interactions.dc.html). */
export const REACTION_LABEL: Record<string, string> = {
  "🔥": "ไฟ",
  "👏": "ปรบมือ",
  "💪": "กล้าม",
  "❤️": "หัวใจ",
  "🎉": "ฉลอง",
};

/** "คุณ, ต้น" — who gave a reaction, me first as "คุณ" (US-8.1 AC6). */
export function reactorNames(members: readonly { displayName: string; isMe: boolean }[]): string {
  return members.map((m) => (m.isMe ? "คุณ" : m.displayName)).join(", ");
}
