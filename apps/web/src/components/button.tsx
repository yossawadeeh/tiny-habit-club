import { cva, type VariantProps } from "class-variance-authority";
import { forwardRef, type ButtonHTMLAttributes } from "react";
import { cn } from "@/lib/utils";

const buttonVariantsRaw = cva(
  "inline-flex min-h-touch items-center justify-center gap-2 rounded-full font-bold no-underline transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ink disabled:cursor-not-allowed disabled:opacity-50",
  {
    variants: {
      intent: {
        primary: "bg-brand text-white hover:text-white",
        secondary: "border border-line bg-card text-ink hover:bg-subtle hover:text-ink",
        dark: "bg-ink-strong text-white hover:text-white",
        danger: "bg-danger text-white hover:text-white",
        ghost: "bg-transparent text-ink hover:bg-subtle hover:text-ink",
      },
      size: {
        sm: "px-4 text-sm",
        md: "min-h-12 px-6 text-[15px]",
        lg: "min-h-14 px-7 text-[17px] font-extrabold",
      },
      block: { true: "w-full" },
    },
    defaultVariants: { intent: "primary", size: "md" },
  },
);

// Merged through cn so a size's min-h (md/lg) replaces the base min-h-touch even when
// callers put the result straight into className without cn (task 030 review).
export const buttonVariants = (options?: VariantProps<typeof buttonVariantsRaw>) =>
  cn(buttonVariantsRaw(options));

export type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> &
  VariantProps<typeof buttonVariantsRaw>;

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
  { className, intent, size, block, type = "button", ...props },
  ref,
) {
  return (
    <button
      ref={ref}
      type={type}
      className={cn(buttonVariants({ intent, size, block }), className)}
      {...props}
    />
  );
});
