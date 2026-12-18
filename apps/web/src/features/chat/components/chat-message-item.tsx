import { Avatar } from "@/components/avatar";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";
import type { ChatMessage } from "../api/chat-api";
import type { PendingMessage } from "../api/use-chat-room";
import { chatTime } from "../utils/chat-time";

// Plain text: URLs stay text (US-10.1 AC2); line breaks and long words wrap.
const BODY = "m-0 whitespace-pre-wrap break-words [overflow-wrap:anywhere] px-3.5 py-2 text-[15px]";

/** Someone else's message: picture, current name, "ออกจาก Club แล้ว" for a leaver, time (AC3, AC11). */
export function OtherMessage({
  message,
  today,
  fresh = false,
}: {
  message: ChatMessage;
  today?: string;
  /** Arrived live just now: fades in (PRD 7.1 M6). */
  fresh?: boolean;
}) {
  const { sender } = message;
  const reduced = useReducedMotion();
  return (
    <li className={cn("flex items-start gap-2", fresh && !reduced && "animate-fade-in")}>
      <Avatar name={sender.displayName} src={sender.avatarUrl} size="sm" />
      <div className="flex min-w-0 max-w-[75%] flex-col items-start gap-1">
        <span className="text-xs text-muted">
          <span className="font-bold text-muted-strong">{sender.displayName}</span>
          {sender.hasLeft ? (
            <span className="ml-1.5 rounded-full bg-subtle px-2 py-0.5 text-fine">
              ออกจาก Club แล้ว
            </span>
          ) : null}{" "}
          · <time dateTime={message.sentAt}>{chatTime(message.sentAt, today)}</time>
        </span>
        <p className={cn(BODY, "rounded-[4px_18px_18px_18px] bg-subtle text-ink")}>
          {message.body}
        </p>
      </div>
    </li>
  );
}

/** My message, confirmed by the server: "07:03 น. · ส่งแล้ว" (Look D). */
export function MyMessage({ message, today }: { message: ChatMessage; today?: string }) {
  return (
    <li className="flex flex-col items-end gap-1">
      <p className={cn(BODY, "max-w-[75%] rounded-[18px_4px_18px_18px] bg-ink-strong text-white")}>
        {message.body}
      </p>
      <span className="text-xs text-muted">
        <time dateTime={message.sentAt}>{chatTime(message.sentAt, today)}</time> · ส่งแล้ว
      </span>
    </li>
  );
}

/** My message on its way, or failed with "ลองใหม่" (US-10.1 AC6). */
export function PendingMyMessage({
  message,
  onRetry,
}: {
  message: PendingMessage;
  onRetry: (clientMsgId: string) => void;
}) {
  const failed = message.status === "failed";
  return (
    <li className="flex flex-col items-end gap-1">
      <p
        className={cn(
          BODY,
          "max-w-[75%] rounded-[18px_4px_18px_18px]",
          failed ? "bg-subtle text-ink" : "bg-ink-strong/70 text-white",
        )}
      >
        {message.body}
      </p>
      {failed ? (
        <span role="alert" className="text-xs text-danger-ink">
          ⚠️ ส่งไม่สำเร็จ ·{" "}
          <button
            type="button"
            className="inline-flex min-h-touch min-w-touch cursor-pointer items-center justify-center border-0 bg-transparent p-0 font-bold text-danger-ink underline"
            onClick={() => {
              onRetry(message.clientMsgId);
            }}
          >
            ลองใหม่
          </button>
        </span>
      ) : (
        <span className="text-xs text-muted">กำลังส่ง…</span>
      )}
    </li>
  );
}
