import { useMediaQuery } from "./use-media-query";

/**
 * Whether the OS asks for less motion (PRD 7.1): then nothing moves, the
 * values just change. The global rule in main.css cuts what CSS animates;
 * components also leave the motion classes and decorations out.
 */
export function useReducedMotion(): boolean {
  return useMediaQuery("(prefers-reduced-motion: reduce)");
}
