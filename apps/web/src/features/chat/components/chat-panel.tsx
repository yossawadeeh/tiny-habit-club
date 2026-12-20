import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Button } from "@/components/button";
import { Skeleton } from "@/components/skeleton";
import { useToast } from "@/components/toast";
import { useFreshKeys } from "@/hooks/use-fresh-keys";
import { useServerToday } from "@/hooks/use-server-today";
import { toApiError } from "@/service/api-error";
import { useChatRoom } from "../api/use-chat-room";
import { useChatTyping } from "../hooks/use-chat-typing";
import { loadReadMarker, readMarkerKey, saveReadMarker } from "../utils/read-marker";
import { countNewFromOthers, mayHaveOlderUnread } from "../utils/unread";
import { ChatComposer } from "./chat-composer";
import { MyMessage, OtherMessage, PendingMyMessage } from "./chat-message-item";
import { RoomPresence } from "./room-presence";
import { TypingIndicator } from "./typing-indicator";

export interface ChatPanelProps {
  clubId: string;
  /** The club's invite link, copied from the empty state (PRD 6.2). */
  inviteLink: string;
  /** Who is looking: my messages are on the right. */
  meId?: string;
  /** The club's members, to name who is typing (task 041). */
  members?: readonly { id: string; displayName: string }[];
  /**
   * The popup it is in is showing. Each time it opens the room shows the
   * latest message: a hidden box loses its scroll position, and landing at
   * the top would load older pages on its own.
   */
  open?: boolean;
  /** ✕ in the header: closes the popup it is in (US-10.1 AC12, [C #65]). */
  onClose?: () => void;
  /**
   * Others' messages after my read marker, among what is loaded (the latest
   * page and what came live), and whether more may be beyond the loaded page:
   * the launcher's red dot while closed ([C #65]).
   */
  onUnreadChange?: (count: number, more: boolean) => void;
}

/** Within this many pixels of the bottom counts as reading the newest. */
const NEAR_BOTTOM = 80;

/**
 * "💬 Chat" on the club page (F10, US-10.1, Look D club.dc.html): the club's
 * one room. The latest 50 messages, older ones on scrolling up (AC8), new
 * ones live over the club's socket (AC4); mine show "กำลังส่ง…" until the
 * server confirms them and "ส่งไม่สำเร็จ · ลองใหม่" if it doesn't (AC6).
 * Shows a skeleton while loading, an invitation in an empty room (PRD 6.2)
 * and "กำลังเชื่อมต่อใหม่…" while the socket is away. Under the room:
 * "ต้นกำลังพิมพ์…" while others type, and my own typing goes out as I type
 * (task 041, AC10).
 */
export function ChatPanel({
  clubId,
  inviteLink,
  meId,
  members,
  open,
  onClose,
  onUnreadChange,
}: ChatPanelProps) {
  const { history, messages, pending, status, send, retry } = useChatRoom(clubId, meId);
  const { typing, notifyTyping, stopTyping } = useChatTyping(clubId, meId);
  const { data: today } = useServerToday();
  const toast = useToast();
  // M6 (PRD 7.1): only a message that arrives live fades in. Newest first, so
  // "leading" counts what lands at the end and not older pages loaded above,
  // and nothing is fresh until the history is in (the first load).
  const fresh = useFreshKeys(
    history.data ? messages.map((m) => String(m.seq)).reverse() : undefined,
    { leading: true },
  );
  const list = useRef<HTMLDivElement>(null);
  const atBottom = useRef(true);
  const { hasNextPage, isFetching, isFetchingNextPage, isFetchNextPageError, fetchNextPage } =
    history;
  const loadOlder = () => {
    void fetchNextPage({ cancelRefetch: false });
  };

  // My read marker on this device (US-10.1 AC12, [C #65]): the newest seq I
  // have seen with the room open, kept per user and club across reloads and
  // logins. Read again when who or which club changes.
  const markerKey = meId ? readMarkerKey(meId, clubId) : null;
  const [stored, setStored] = useState(() => ({
    key: markerKey,
    seq: meId ? loadReadMarker(meId, clubId) : null,
  }));
  if (stored.key !== markerKey) {
    setStored({ key: markerKey, seq: meId ? loadReadMarker(meId, clubId) : null });
  }
  const marker = stored.seq;
  const newest = messages.at(-1)?.seq ?? 0;
  const loaded = history.data !== undefined;
  // The first time on this device what is there counts as read; while open,
  // everything shown is read. The marker only moves up.
  useEffect(() => {
    if (!meId || !loaded) return;
    if (marker !== null && (!open || newest <= marker)) return;
    const next = saveReadMarker(meId, clubId, newest);
    setStored({ key: readMarkerKey(meId, clubId), seq: next });
  }, [meId, clubId, loaded, open, newest, marker]);
  // Read in another tab of this browser: follow it.
  useEffect(() => {
    if (!meId) return;
    const key = readMarkerKey(meId, clubId);
    const onStorage = (e: StorageEvent) => {
      if (e.key !== key) return;
      const seq = loadReadMarker(meId, clubId);
      if (seq !== null) setStored((s) => (s.key === key && (s.seq ?? -1) < seq ? { key, seq } : s));
    };
    window.addEventListener("storage", onStorage);
    return () => {
      window.removeEventListener("storage", onStorage);
    };
  }, [meId, clubId]);
  // Derived from the messages themselves: a resync or a resume that brings a
  // message again cannot count it twice.
  const unread = marker === null || !loaded ? 0 : countNewFromOthers(messages, marker, meId);
  const more =
    unread > 0 && marker !== null && mayHaveOlderUnread(messages, marker, history.hasNextPage);
  const onUnreadRef = useRef(onUnreadChange);
  useEffect(() => {
    onUnreadRef.current = onUnreadChange;
  }, [onUnreadChange]);
  useEffect(() => {
    onUnreadRef.current?.(unread, more);
  }, [unread, more]);

  // Keep the view where it was: at the bottom when it was there (new
  // messages, my own), in place when older ones arrive on top.
  const first = messages.at(0)?.seq;
  const count = messages.length + pending.length;
  const height = useRef(0);
  const firstSeen = useRef<number | undefined>(undefined);
  useLayoutEffect(() => {
    const el = list.current;
    if (!el) return;
    if (firstSeen.current !== undefined && first !== undefined && first < firstSeen.current) {
      el.scrollTop += el.scrollHeight - height.current;
    } else if (atBottom.current) {
      el.scrollTop = el.scrollHeight;
    }
    firstSeen.current = first;
    height.current = el.scrollHeight;
  }, [first, count]);
  // Opening the popup: back to the latest, before the browser paints (and
  // before the sentinel near the top could be seen and load an older page).
  useLayoutEffect(() => {
    const el = list.current;
    if (!open || !el) return;
    atBottom.current = true;
    el.scrollTop = el.scrollHeight;
    height.current = el.scrollHeight;
  }, [open]);
  // A hidden panel (the phone's other tabs) has no height to scroll: when it
  // shows, or resizes, stay at the bottom if that is where the reader was.
  useEffect(() => {
    const el = list.current;
    if (!el || typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(() => {
      if (atBottom.current) el.scrollTop = el.scrollHeight;
      height.current = el.scrollHeight;
    });
    ro.observe(el);
    return () => {
      ro.disconnect();
    };
  }, []);

  // Scrolling near the top loads the older page.
  const sentinel = useRef<HTMLDivElement>(null);
  const canAutoLoad = hasNextPage && !isFetching && !isFetchNextPageError;
  useEffect(() => {
    const el = sentinel.current;
    if (!el || !canAutoLoad || typeof IntersectionObserver === "undefined") return;
    const io = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) void fetchNextPage({ cancelRefetch: false });
      },
      { root: list.current, rootMargin: "120px" },
    );
    io.observe(el);
    return () => {
      io.disconnect();
    };
  }, [canAutoLoad, fetchNextPage]);

  const copyInvite = () => {
    navigator.clipboard.writeText(inviteLink).then(
      () => {
        toast.show("คัดลอกลิงก์แล้ว");
      },
      () => {
        toast.show("คัดลอกไม่สำเร็จ ลองกดค้างที่ลิงก์แล้วคัดลอกเอง", "error");
      },
    );
  };

  let body;
  if (history.isPending) {
    body = (
      <div aria-busy="true" aria-label="กำลังโหลด Chat" className="flex flex-col gap-3">
        <Skeleton className="h-9 w-2/3 rounded-full" />
        <Skeleton className="h-9 w-1/2 self-end rounded-full" />
        <Skeleton className="h-9 w-3/5 rounded-full" />
      </div>
    );
  } else if (history.data === undefined) {
    body = (
      <div role="alert" className="flex flex-col items-start gap-3">
        <p className="m-0 text-sm">โหลด Chat ไม่สำเร็จ: {toApiError(history.error).message}</p>
        <Button
          size="sm"
          intent="secondary"
          onClick={() => {
            void history.refetch();
          }}
        >
          ลองใหม่
        </Button>
      </div>
    );
  } else if (count === 0) {
    body = (
      <div className="flex flex-col items-start gap-3">
        <p className="m-0 text-sm text-muted-strong">ทักทายเพื่อนใน Club เป็นคนแรก 👋</p>
        <Button size="sm" intent="secondary" onClick={copyInvite}>
          🔗 คัดลอก Invite Link
        </Button>
      </div>
    );
  } else {
    body = (
      <>
        <div ref={sentinel} aria-hidden="true" />
        {isFetchingNextPage ? (
          <div aria-busy="true" aria-label="กำลังโหลดข้อความก่อนหน้า" className="flex gap-2">
            <Skeleton className="h-9 w-1/2 rounded-full" />
          </div>
        ) : isFetchNextPageError ? (
          <div role="alert" className="flex flex-wrap items-center gap-3">
            <p className="m-0 text-sm">โหลดข้อความก่อนหน้าไม่สำเร็จ</p>
            <Button size="sm" intent="secondary" onClick={loadOlder}>
              ลองใหม่
            </Button>
          </div>
        ) : hasNextPage ? (
          <Button size="sm" intent="ghost" className="self-center" onClick={loadOlder}>
            ดูข้อความก่อนหน้า
          </Button>
        ) : null}
        <ol aria-label="ข้อความใน Chat" className="m-0 flex list-none flex-col gap-2.5 p-0">
          {messages.map((m) =>
            m.sender.id === meId ? (
              <MyMessage key={m.seq} message={m} today={today} />
            ) : (
              <OtherMessage
                key={m.seq}
                message={m}
                today={today}
                fresh={fresh.has(String(m.seq))}
              />
            ),
          )}
          {pending.map((p) => (
            <PendingMyMessage key={p.clientMsgId} message={p} onRetry={retry} />
          ))}
        </ol>
      </>
    );
  }

  // The popup's room (Look D LayoutDOpen, [C #65]): the header and the
  // composer stay, the messages scroll between them.
  return (
    <section aria-labelledby="chat-title" className="flex h-full min-h-0 flex-col bg-card">
      <div className="flex items-start justify-between gap-3 border-b border-line-soft px-[18px] py-3.5">
        <div className="flex min-w-0 flex-col gap-0.5">
          <h2 id="chat-title" className="m-0 text-[17px] font-extrabold">
            💬 Chat
          </h2>
          <RoomPresence clubId={clubId} members={members} meId={meId} />
          {status === "reconnecting" ? (
            <span role="status" className="text-xs text-muted">
              กำลังเชื่อมต่อใหม่…
            </span>
          ) : null}
        </div>
        {onClose ? (
          <button
            type="button"
            aria-label="ปิดแชท"
            onClick={onClose}
            className="flex size-touch shrink-0 cursor-pointer items-center justify-center rounded-full border border-line bg-card text-lg text-ink hover:bg-subtle"
          >
            ✕
          </button>
        ) : null}
      </div>
      <div
        ref={list}
        onScroll={(e) => {
          const el = e.currentTarget;
          atBottom.current = el.scrollHeight - el.scrollTop - el.clientHeight < NEAR_BOTTOM;
        }}
        className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-[18px] py-3"
      >
        {body}
      </div>
      <div className="flex flex-col gap-2 border-t border-line-soft px-[18px] pt-2 pb-3.5">
        <TypingIndicator
          names={typing.map((id) => members?.find((m) => m.id === id)?.displayName)}
        />
        <ChatComposer
          onTyping={notifyTyping}
          onSend={(text) => {
            atBottom.current = true; // my own message: show it
            stopTyping();
            send(text);
          }}
        />
      </div>
    </section>
  );
}
