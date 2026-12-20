import { type ReactNode } from "react";
import { Link } from "react-router-dom";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";
import { ctaPrimary } from "../utils/cta";

interface PrimaryCtaProps {
  to: string;
  children: ReactNode;
  className?: string;
}

/**
 * The big orange button with a ring that swells and fades behind it (PRD 7.1 M11) and a small
 * lift on hover. The ring is a sibling of the link, behind it, so the button itself (its name,
 * size and colour) is the one it always was. No ring under reduced motion.
 */
export function PrimaryCta({ to, children, className }: PrimaryCtaProps) {
  const reduced = useReducedMotion();
  return (
    <span className="hover-lift relative isolate inline-flex">
      {!reduced && (
        <span
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 -z-10 animate-cta-ring rounded-full bg-brand"
        />
      )}
      <Link to={to} className={cn(ctaPrimary, className)}>
        {children}
      </Link>
    </span>
  );
}
