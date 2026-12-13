import { buttonVariants } from "@/components/button";
import { cn } from "@/lib/utils";

// `!` on the height: tailwind-merge does not know the custom `touch` spacing, so it keeps
// buttonVariants' `min-h-touch`, which comes later in the CSS and would win (issue 030).

/** Look D Landing `.btn`: the big orange pill with a soft orange glow. */
export const ctaPrimary = cn(buttonVariants({ size: "lg" }), "min-h-[58px]! px-[30px] shadow-cta");

/** Look D Landing `.btn2`: the white pill next to the main CTA. */
export const ctaSecondary = cn(
  buttonVariants({ intent: "ghost", size: "lg" }),
  "min-h-[58px]! bg-card px-[26px] font-bold hover:bg-subtle",
);
