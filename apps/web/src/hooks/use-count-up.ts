import { useEffect, useState } from "react";
import { useReducedMotion } from "./use-reduced-motion";

export interface UseCountUpOptions {
  /** Wait before the first step. */
  delayMs?: number;
  /** Time between one number and the next. */
  stepMs?: number;
  /** Hold at 0 until true (e.g. until the card is seen). */
  enabled?: boolean;
}

/**
 * Counts 0, 1, ... up to `target` (PRD 7.1 M12). Under reduced motion it is the target at once.
 * The timers are cleared when the component goes away.
 */
export function useCountUp(
  target: number,
  { delayMs = 0, stepMs = 400, enabled = true }: UseCountUpOptions = {},
): number {
  const reduced = useReducedMotion();
  const [value, setValue] = useState(0);

  useEffect(() => {
    if (reduced || !enabled) return;
    const timers: number[] = [];
    for (let n = 1; n <= target; n += 1) {
      timers.push(
        window.setTimeout(
          () => {
            setValue(n);
          },
          delayMs + (n - 1) * stepMs,
        ),
      );
    }
    return () => {
      for (const t of timers) window.clearTimeout(t);
    };
  }, [reduced, enabled, target, delayMs, stepMs]);

  return reduced ? target : value;
}
