import { forwardRef, useId, type TextareaHTMLAttributes } from "react";
import { charCount } from "@/lib/text";
import { CHECK_IN_MESSAGE_MAX } from "../utils/check-in-schema";

export interface MessageFieldProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  value: string;
  error?: string;
}

/** "💬 ข้อความ (ไม่บังคับ)" with a live x/500 counter (Look D check-in.dc.html). */
export const MessageField = forwardRef<HTMLTextAreaElement, MessageFieldProps>(
  function MessageField({ value, error, ...props }, ref) {
    const id = useId();
    const count = charCount(value);
    return (
      <div className="flex flex-col gap-[7px]">
        <label htmlFor={id} className="text-sm font-bold">
          💬 ข้อความ <span className="font-normal text-muted">(ไม่บังคับ)</span>
        </label>
        <textarea
          ref={ref}
          id={id}
          rows={3}
          value={value}
          aria-invalid={error ? true : undefined}
          aria-describedby={`${id}-count`}
          className="w-full resize-y rounded-input border-[1.5px] border-transparent bg-subtle px-4 py-3 text-[15px] outline-none focus-visible:border-ink-strong"
          {...props}
        />
        <div className="flex justify-between gap-3 text-[13px]">
          <span className="text-danger-ink">{error ? `⚠️ ${error}` : null}</span>
          <span
            id={`${id}-count`}
            className={count > CHECK_IN_MESSAGE_MAX ? "font-bold text-danger-ink" : "text-muted"}
          >
            {count}/{CHECK_IN_MESSAGE_MAX}
          </span>
        </div>
      </div>
    );
  },
);
