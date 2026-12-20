import { useEffect, useRef, useState, type RefObject } from "react";

export interface UseInViewOptions {
  /** Share of the element that must show before it counts as seen. */
  threshold?: number;
  /** Shrinks the viewport a little at the bottom so things reveal once they are really on screen. */
  rootMargin?: string;
  /** No observing: the element counts as seen from the start (reduced motion). */
  disabled?: boolean;
}

/**
 * Whether the element has scrolled into view, once (it stays true afterwards and the
 * observer is let go). Where there is no IntersectionObserver, or it cannot be created,
 * it is true from the start, so content waiting on it is never left hidden (PRD 7.1 M10).
 */
export function useInView<T extends HTMLElement>({
  threshold = 0.15,
  rootMargin = "0px 0px -6% 0px",
  disabled = false,
}: UseInViewOptions = {}): { ref: RefObject<T | null>; inView: boolean } {
  const ref = useRef<T>(null);
  const [seen, setSeen] = useState(() => typeof IntersectionObserver === "undefined");
  const inView = disabled || seen;

  useEffect(() => {
    const el = ref.current;
    if (inView || !el) return;
    let observer: IntersectionObserver;
    try {
      observer = new IntersectionObserver(
        (entries) => {
          if (entries.some((entry) => entry.isIntersecting)) {
            setSeen(true);
            observer.disconnect();
          }
        },
        { threshold, rootMargin },
      );
    } catch {
      setSeen(true);
      return;
    }
    observer.observe(el);
    return () => {
      observer.disconnect();
    };
  }, [inView, threshold, rootMargin]);

  return { ref, inView };
}
