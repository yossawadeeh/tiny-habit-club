import { type CSSProperties } from "react";
import { useReducedMotion } from "./use-reduced-motion";

export interface Enter {
  className: string | undefined;
  style: CSSProperties | undefined;
}

/**
 * A one-time entrance (PRD 7.1 M14): a panel or card rises a little and fades in when it first
 * shows, `delayMs` later for the stagger. CSS only: no observer, and the animation has no fill
 * after it ends, so nothing is left transformed. Under reduced motion, or when `enabled` is
 * false, there is no class and no style: it is simply there.
 */
export function useEnter(delayMs = 0, enabled = true): Enter {
  const reduced = useReducedMotion();
  if (reduced || !enabled) return { className: undefined, style: undefined };
  return {
    className: "animate-enter",
    style: delayMs > 0 ? { animationDelay: `${String(delayMs)}ms` } : undefined,
  };
}
