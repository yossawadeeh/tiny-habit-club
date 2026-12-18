import { useState, type ReactNode } from "react";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";

export interface BumpProps {
  /** The number shown; the bump plays when it goes up (PRD 7.1 M1, M3). */
  value: number;
  children: ReactNode;
  className?: string;
  /** What plays on an increase: the number's own bump, or a pop (the emoji of a reaction, M5). */
  animation?: "bump" | "pop";
}

/**
 * A number that bumps in when it goes up, for "นับขึ้น" (PRD 7.1 M1 progress
 * and Streak, M3 X/Y). Going down, or the first time shown, changes quietly.
 * Under reduced motion it just changes.
 */
export function Bump({ value, children, className, animation = "bump" }: BumpProps) {
  const reduced = useReducedMotion();
  const [seen, setSeen] = useState(value);
  // Bumped once per increase; as the key it restarts the animation each time.
  const [bumps, setBumps] = useState(0);
  if (value !== seen) {
    setSeen(value);
    if (value > seen) setBumps(bumps + 1);
  }
  return (
    <span
      key={bumps}
      className={cn(
        "inline-block",
        bumps > 0 && !reduced && (animation === "pop" ? "animate-pop" : "animate-bump"),
        className,
      )}
    >
      {children}
    </span>
  );
}
