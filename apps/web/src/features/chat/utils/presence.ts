/** How many names the room header spells out before counting the rest. */
const MAX_NAMES = 3;

/**
 * The room header's text (US-11.1, Look D club.dc.html "แฟน, ต้น, มายด์ อยู่ในห้อง"),
 * without the green dot: up to 3 names, then "และอีก N คน"; null when nobody is in.
 */
export function presenceText(names: readonly string[]): string | null {
  if (names.length === 0) return null;
  const shown = names.slice(0, MAX_NAMES).join(", ");
  const rest = names.length - MAX_NAMES;
  return `${shown}${rest > 0 ? ` และอีก ${String(rest)} คน` : ""} อยู่ในห้อง`;
}
