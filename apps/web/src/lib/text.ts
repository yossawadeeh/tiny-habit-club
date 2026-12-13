/** Count user-perceived characters (a Thai letter with its marks, or one emoji = 1), same as the API. */
export function charCount(s: string): number {
  return Array.from(new Intl.Segmenter("th", { granularity: "grapheme" }).segment(s)).length;
}

/**
 * Trims white space from both ends exactly like the API's TrimText: what
 * trim() removes (U+FEFF included) plus U+0085. Used where both sides must
 * agree, e.g. the typed name that confirms deleting a club ([C #39]).
 */
export function trimText(s: string): string {
  return s.replace(/^[\s\u0085]+|[\s\u0085]+$/g, "");
}
