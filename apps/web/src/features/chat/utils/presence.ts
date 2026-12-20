/** How many names the room header spells out before counting the rest. */
const MAX_NAMES = 3;

/**
 * The room header's text (US-11.1, Look D club.dc.html "คุณ, ต้น, แฟน อยู่ในห้อง"),
 * without the green dot: "คุณ" first when I am in ([C #65]), then the others,
 * up to 3 names in all, then "และอีก N คน"; "คุณอยู่ในห้อง" when only I am;
 * null when nobody is in. `others` are names of the others only.
 */
export function presenceText(others: readonly string[], me = false): string | null {
  const names = me ? ["คุณ", ...others] : others;
  if (names.length === 0) return null;
  if (me && others.length === 0) return "คุณอยู่ในห้อง";
  const shown = names.slice(0, MAX_NAMES).join(", ");
  const rest = names.length - MAX_NAMES;
  return `${shown}${rest > 0 ? ` และอีก ${String(rest)} คน` : ""} อยู่ในห้อง`;
}
