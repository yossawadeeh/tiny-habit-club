/**
 * What a signed-in user keeps in this tab's sessionStorage (the chat's unsent
 * messages, E7) lives under this prefix. It survives a trip to Login when the
 * session runs out, but logging out on purpose clears it: the next person on
 * this device must not find it.
 */
export const TAB_DRAFTS_PREFIX = "thc.";

export function clearTabDrafts(): void {
  try {
    const keys: string[] = [];
    for (let i = 0; i < sessionStorage.length; i++) {
      const k = sessionStorage.key(i);
      if (k?.startsWith(TAB_DRAFTS_PREFIX)) keys.push(k);
    }
    for (const k of keys) sessionStorage.removeItem(k);
  } catch {
    // Storage blocked: nothing was kept either.
  }
}
