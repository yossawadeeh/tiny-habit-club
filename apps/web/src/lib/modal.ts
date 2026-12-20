const FOCUSABLE =
  'a[href], button:not(:disabled), input:not(:disabled):not([type="hidden"]), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])';

/**
 * Makes every other child of the body inert (no focus, no clicks, hidden from
 * screen readers) for a modal layer, except `keep` (the layer's own root, a
 * child of the body), the toast region, which has to stay readable above it
 * (task 055), and what is already inert. Returns the undo.
 * `spareModals`: also leave open dialogs (`[data-modal-layer]`) alone, for a
 * layer that can turn modal under one (the chat's phone sheet when the screen
 * narrows while a dialog is open over it). A dialog itself does not spare
 * them: the one below it goes inert.
 */
export function inertOutside(
  keep: Element | null,
  { spareModals = false }: { spareModals?: boolean } = {},
): () => void {
  const inerted: Element[] = [];
  for (const el of Array.from(document.body.children)) {
    if (el === keep || el.hasAttribute("data-toast-region") || el.hasAttribute("inert")) continue;
    if (spareModals && el.hasAttribute("data-modal-layer")) continue;
    el.setAttribute("inert", "");
    inerted.push(el);
  }
  return () => {
    for (const el of inerted) el.removeAttribute("inert");
  };
}

/** Keeps Tab and Shift+Tab cycling inside `panel` (a modal layer's focus trap). */
export function trapTab(e: KeyboardEvent, panel: HTMLElement): void {
  if (e.key !== "Tab") return;
  const items = Array.from(panel.querySelectorAll<HTMLElement>(FOCUSABLE));
  if (items.length === 0) {
    e.preventDefault();
    return;
  }
  const first = items.at(0);
  const last = items.at(-1);
  if (!first || !last) return;
  const active = document.activeElement;
  if (!panel.contains(active)) {
    e.preventDefault();
    (e.shiftKey ? last : first).focus();
  } else if (e.shiftKey && active === first) {
    e.preventDefault();
    last.focus();
  } else if (!e.shiftKey && active === last) {
    e.preventDefault();
    first.focus();
  }
}
