/**
 * The line under the chat room (US-10.1 AC10): "ต้นกำลังพิมพ์…" for one
 * typer, "2 คนกำลังพิมพ์…" for several, null for none. A name is undefined
 * when the typer isn't known (yet) to the page: "มีคนกำลังพิมพ์…" then.
 */
export function typingText(names: readonly (string | undefined)[]): string | null {
  if (names.length === 0) return null;
  if (names.length === 1) return `${names[0] ?? "มีคน"}กำลังพิมพ์…`;
  return `${String(names.length)} คนกำลังพิมพ์…`;
}
