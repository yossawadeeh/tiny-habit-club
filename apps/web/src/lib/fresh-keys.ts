/**
 * Keys in next that were not in known (a new activity, a member who just
 * checked in), for animating what is new (PRD 7.1 M2, M3).
 *
 * leading: only the keys before the first known one count. A feed shown
 * newest first gets new items on top and older pages at the bottom; only the
 * ones on top are news.
 */
export function freshKeys(
  known: ReadonlySet<string>,
  next: readonly string[],
  leading: boolean,
): ReadonlySet<string> {
  const fresh = new Set<string>();
  for (const key of next) {
    if (known.has(key)) {
      if (leading) break;
      continue;
    }
    fresh.add(key);
  }
  return fresh;
}
