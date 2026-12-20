import { type CSSProperties, type RefObject } from "react";
import { useInView } from "./use-in-view";
import { useReducedMotion } from "./use-reduced-motion";

export interface Reveal<T extends HTMLElement> {
  ref: RefObject<T | null>;
  className: string | undefined;
  style: CSSProperties | undefined;
}

/**
 * Scroll reveal (PRD 7.1 M10): the element waits invisible (`opacity-0`) until it scrolls into
 * view, then rises and fades in once (`animate-reveal`, `delayMs` for the stagger).
 * Under reduced motion, or with no IntersectionObserver, it is simply there: no class, no wait.
 */
export function useReveal<T extends HTMLElement>(delayMs = 0): Reveal<T> {
  const reduced = useReducedMotion();
  const { ref, inView } = useInView<T>({ disabled: reduced });
  if (reduced) return { ref, className: undefined, style: undefined };
  if (!inView) return { ref, className: "opacity-0", style: undefined };
  return {
    ref,
    className: "animate-reveal",
    style: delayMs > 0 ? { animationDelay: `${String(delayMs)}ms` } : undefined,
  };
}
