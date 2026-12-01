import { forwardRef, useId, type InputHTMLAttributes } from "react";
import { cn } from "@/lib/utils";

export type TextFieldProps = InputHTMLAttributes<HTMLInputElement> & {
  label: string;
  hint?: string;
  error?: string;
};

/** Labelled input with hint and error message (Look D register/login forms). */
export const TextField = forwardRef<HTMLInputElement, TextFieldProps>(function TextField(
  { label, hint, error, id, className, ...props },
  ref,
) {
  const autoId = useId();
  const inputId = id ?? autoId;
  const hintId = `${inputId}-hint`;
  const errorId = `${inputId}-error`;
  const describedBy = [error ? errorId : null, hint ? hintId : null].filter(Boolean).join(" ");
  return (
    <div className="flex flex-col gap-[7px]">
      <label htmlFor={inputId} className="text-sm font-bold">
        {label}
      </label>
      <input
        ref={ref}
        id={inputId}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy || undefined}
        className={cn(
          "min-h-[52px] w-full rounded-input border-[1.5px] border-transparent bg-subtle px-4 text-[15px] text-ink outline-none focus-visible:border-ink-strong",
          error && "border-danger bg-danger-soft",
          className,
        )}
        {...props}
      />
      {error ? (
        <span id={errorId} className="text-[13px] text-danger-ink">
          ⚠️ {error}
        </span>
      ) : null}
      {hint ? (
        <span id={hintId} className="text-[13px] text-muted">
          {hint}
        </span>
      ) : null}
    </div>
  );
});
