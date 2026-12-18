import { useState } from "react";
import { charCount } from "@/lib/text";
import { CHAT_MAX_CHARS, checkBody } from "../utils/body";

/** Shows the count from this many characters on. */
const COUNT_FROM = 900;

/**
 * The message box: Enter or ➤ sends 1–1,000 characters (US-10.1 AC2).
 * onTyping runs on each change that leaves something in the box (the room
 * limits how often it tells the others, task 041).
 */
export function ChatComposer({
  onSend,
  onTyping,
}: {
  onSend: (body: string) => void;
  onTyping?: () => void;
}) {
  const [text, setText] = useState("");
  const { body, problem } = checkBody(text);
  const count = charCount(body);
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        if (problem) return;
        onSend(body);
        setText("");
      }}
      className="flex flex-col gap-1.5"
    >
      <div className="flex gap-2">
        <label htmlFor="chat-input" className="sr-only">
          พิมพ์ข้อความ
        </label>
        <input
          id="chat-input"
          value={text}
          autoComplete="off"
          placeholder="ให้กำลังใจเพื่อน…"
          aria-invalid={problem === "too-long"}
          aria-describedby={count >= COUNT_FROM ? "chat-count" : undefined}
          onChange={(e) => {
            setText(e.target.value);
            if (e.target.value.trim() !== "") onTyping?.();
          }}
          className="min-h-12 min-w-0 flex-1 rounded-full border-0 bg-subtle px-4 text-[15px]"
        />
        <button
          type="submit"
          aria-label="ส่งข้อความ"
          disabled={problem !== null}
          className="size-12 shrink-0 cursor-pointer rounded-full border-0 bg-ink-strong text-lg text-white disabled:cursor-not-allowed disabled:opacity-50"
        >
          ➤
        </button>
      </div>
      {count >= COUNT_FROM ? (
        <p
          id="chat-count"
          role={problem === "too-long" ? "alert" : undefined}
          className={
            problem === "too-long" ? "m-0 text-xs text-danger-ink" : "m-0 text-xs text-muted"
          }
        >
          {problem === "too-long"
            ? `ข้อความยาวเกิน ${CHAT_MAX_CHARS.toLocaleString("en-US")} ตัวอักษร (${count.toLocaleString("en-US")})`
            : `${count.toLocaleString("en-US")}/${CHAT_MAX_CHARS.toLocaleString("en-US")}`}
        </p>
      ) : null}
    </form>
  );
}
