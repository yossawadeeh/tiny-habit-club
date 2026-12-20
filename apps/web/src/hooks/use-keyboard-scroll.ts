import { useEffect, type RefObject } from "react";

const ARROW = 48;

/**
 * The app shell's content box is the only thing that scrolls ([C #69]), but the browser sends
 * PageUp / PageDown / Home / End / Space / arrows to the window when nothing is focused, or to the
 * ancestors of the focused element (the menu has none that scrolls): they would do nothing.
 * This sends them to the content box in the two places where they have no other meaning:
 * - nothing focused (the page body): PageUp/Down, Home/End, Space (Shift+Space up), arrows;
 * - on a link or button in the menu: PageUp/Down, Home/End only (Space and Enter are theirs).
 * Not in a text field, an open menu or dialog, not with Ctrl/Alt/Meta, and only where the box is the
 * scroller (a phone scrolls the window) and has something to scroll.
 */
export function useKeyboardScroll(ref: RefObject<HTMLElement | null>): void {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const el = ref.current;
      if (!el || e.defaultPrevented || e.altKey || e.ctrlKey || e.metaKey) return;
      if (getComputedStyle(el).overflowY !== "auto" || el.scrollHeight <= el.clientHeight) return;
      const target = e.target;
      if (!(target instanceof Element)) return;
      if (document.querySelector('[aria-modal="true"]')) return;
      const onBody = target === document.body;
      if (!onBody && (!target.closest("nav") || target.closest('[role="menu"]'))) return;

      const page = Math.round(el.clientHeight * 0.875);
      let delta: number | null = null;
      let to: number | null = null;
      switch (e.key) {
        case "PageDown":
          delta = page;
          break;
        case "PageUp":
          delta = -page;
          break;
        case "Home":
          to = 0;
          break;
        case "End":
          to = el.scrollHeight - el.clientHeight;
          break;
        case " ":
          if (onBody) delta = e.shiftKey ? -page : page;
          break;
        case "ArrowDown":
          if (onBody) delta = ARROW;
          break;
        case "ArrowUp":
          if (onBody) delta = -ARROW;
          break;
      }
      if (delta === null && to === null) return;
      e.preventDefault();
      el.scrollTop = to ?? el.scrollTop + (delta ?? 0);
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("keydown", onKey);
    };
  }, [ref]);
}
