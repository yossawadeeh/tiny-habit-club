/** Count user-perceived characters (a Thai letter with its marks, or one emoji = 1), same as the API. */
export function charCount(s: string): number {
  return Array.from(new Intl.Segmenter("th", { granularity: "grapheme" }).segment(s)).length;
}
