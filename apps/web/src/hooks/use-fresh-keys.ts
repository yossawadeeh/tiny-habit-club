import { useState } from "react";
import { freshKeys } from "@/lib/fresh-keys";

const NONE: ReadonlySet<string> = new Set();

interface Seen {
  known: ReadonlySet<string> | null;
  fresh: ReadonlySet<string>;
}

/**
 * The keys that appeared since the list last changed, so a new item can play
 * its entrance (PRD 7.1 M2, M3). Nothing is fresh on the first load (keys
 * undefined = not loaded yet), so opening the page does not animate everything.
 * The set stays until the list changes again; a CSS animation only plays when
 * its element mounts, so keeping the class does not replay it.
 *
 * leading: see freshKeys (a feed with older pages appended below).
 */
export function useFreshKeys(
  keys: readonly string[] | undefined,
  { leading = false }: { leading?: boolean } = {},
): ReadonlySet<string> {
  const [seen, setSeen] = useState<Seen>({ known: null, fresh: NONE });
  if (keys) {
    const { known } = seen;
    const same = known !== null && known.size === keys.length && keys.every((k) => known.has(k));
    if (!same) {
      setSeen({
        known: new Set(keys),
        fresh: known ? freshKeys(known, keys, leading) : NONE,
      });
    }
  }
  return seen.fresh;
}
