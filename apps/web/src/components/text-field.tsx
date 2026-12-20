import { forwardRef, useId, useState, type InputHTMLAttributes } from "react";
import { cn } from "@/lib/utils";

export type TextFieldProps = InputHTMLAttributes<HTMLInputElement> & {
  label: string;
  hint?: string;
  error?: string;
  /** `alert` makes a screen reader read the error as soon as it appears (a form with one field). */
  errorRole?: "alert";
};

/**
 * Labelled input with hint and error message (Look D register/login forms).
 * A `type="password"` field gets an eye button to show or hide what was typed.
 */
export const TextField = forwardRef<HTMLInputElement, TextFieldProps>(function TextField(
  { label, hint, error, errorRole, id, className, type, ...props },
  ref,
) {
  const autoId = useId();
  const [revealed, setRevealed] = useState(false);
  const inputId = id ?? autoId;
  const hintId = `${inputId}-hint`;
  const errorId = `${inputId}-error`;
  const describedBy = [error ? errorId : null, hint ? hintId : null].filter(Boolean).join(" ");
  const isPassword = type === "password";
  return (
    <div className="flex flex-col gap-[7px]">
      <label htmlFor={inputId} className="text-sm font-bold">
        {label}
      </label>
      <div className="relative">
        <input
          ref={ref}
          id={inputId}
          type={isPassword && revealed ? "text" : type}
          {...(isPassword && {
            // Shown as type="text", mobile keyboards would otherwise capitalize
            // or autocorrect the password while the user types it.
            autoCapitalize: "none",
            autoCorrect: "off",
            spellCheck: false,
          })}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedBy || undefined}
          className={cn(
            "min-h-[52px] w-full rounded-input border-[1.5px] border-transparent bg-subtle px-4 text-[15px] text-ink outline-none focus-visible:border-ink-strong",
            error && "border-danger bg-danger-soft",
            isPassword && "pr-touch",
            className,
          )}
          {...props}
        />
        {isPassword ? (
          <button
            type="button"
            aria-label="แสดงรหัสผ่าน"
            aria-pressed={revealed}
            aria-controls={inputId}
            onClick={() => {
              setRevealed((v) => !v);
            }}
            className="absolute top-1/2 right-1 flex size-touch -translate-y-1/2 items-center justify-center rounded-full text-muted transition-colors hover:text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ink"
          >
            <EyeIcon crossed={revealed} />
          </button>
        ) : null}
      </div>
      {error ? (
        <span id={errorId} role={errorRole} className="text-note text-danger-ink">
          ⚠️ {error}
        </span>
      ) : null}
      {hint ? (
        <span id={hintId} className="text-note text-muted">
          {hint}
        </span>
      ) : null}
    </div>
  );
});

/** Eye outline; crossed out while the password is shown (tap again to hide). */
function EyeIcon({ crossed }: { crossed: boolean }) {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 24 24"
      width="20"
      height="20"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12Z" />
      <circle cx="12" cy="12" r="3" />
      {crossed ? <path d="M4 4l16 16" /> : null}
    </svg>
  );
}
