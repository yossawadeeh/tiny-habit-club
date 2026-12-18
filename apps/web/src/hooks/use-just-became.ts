import { useState } from "react";
import { useReducedMotion } from "./use-reduced-motion";

/**
 * True once a flag has turned from false to true while shown (the goal was
 * reached just now: PRD 7.1 M4), so it can pop. A flag that is already true
 * when first shown (opening the page, a refresh) does not play. Stays true
 * until it goes false again; a CSS animation only plays when its element
 * mounts or the class is added, so keeping the class does not replay it.
 * Under reduced motion it is always false.
 */
export function useJustBecame(flag: boolean): boolean {
  const reduced = useReducedMotion();
  const [state, setState] = useState({ seen: flag, became: false });
  if (flag !== state.seen) setState({ seen: flag, became: flag });
  return state.became && !reduced;
}
