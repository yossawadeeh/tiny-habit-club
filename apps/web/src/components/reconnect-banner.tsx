import { useEffect, useState } from "react";
import type { StreamStatus } from "@/service/club-stream";

/** A drop shorter than this goes unnoticed (plan approved 18 Dec 2026). */
export const RECONNECT_BANNER_DELAY_MS = 2000;
/** How long "✅ เชื่อมต่อแล้ว" stays (interactions.dc.html). */
export const RECONNECTED_MS = 2000;

type Shown = "none" | "reconnecting" | "reconnected";

/**
 * "📡 กำลังเชื่อมต่อใหม่… ข้อมูลอาจไม่ล่าสุด" at the top of the club page's
 * content while the live stream is down for more than 2 seconds, then
 * "✅ เชื่อมต่อแล้ว" for 2 seconds once it is back (US-9.1 AC6).
 */
export function ReconnectBanner({ status }: { status: StreamStatus }) {
  const [shown, setShown] = useState<Shown>("none");
  const down = status === "connecting" || status === "reconnecting";

  useEffect(() => {
    if (!down) return;
    const timer = setTimeout(() => {
      setShown("reconnecting");
    }, RECONNECT_BANNER_DELAY_MS);
    return () => {
      clearTimeout(timer);
    };
  }, [down]);

  const [prevStatus, setPrevStatus] = useState(status);
  if (prevStatus !== status) {
    // Adjust state while rendering (no effect needed) when the status changes.
    setPrevStatus(status);
    if (status === "open") setShown((s) => (s === "reconnecting" ? "reconnected" : "none"));
    if (status === "ended") setShown("none");
  }

  useEffect(() => {
    if (shown !== "reconnected") return;
    const timer = setTimeout(() => {
      setShown("none");
    }, RECONNECTED_MS);
    return () => {
      clearTimeout(timer);
    };
  }, [shown]);

  if (shown === "none") return null;
  return (
    <div
      role="status"
      data-testid="reconnect-banner"
      className="flex items-center gap-2.5 rounded-[14px] bg-warn-soft px-3.5 py-2.5 text-[13px] font-bold text-warn-ink"
    >
      {shown === "reconnecting" ? "📡 กำลังเชื่อมต่อใหม่… ข้อมูลอาจไม่ล่าสุด" : "✅ เชื่อมต่อแล้ว"}
    </div>
  );
}
