import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useMemo, useState } from "react";
import { useParams } from "react-router-dom";
import { ActivityFeed } from "@/features/activity";
import { ChatPanel } from "@/features/chat";
import { authKeys, useSession } from "@/features/auth";
import {
  CancelCheckInDialog,
  CheckInControl,
  CheckInDialog,
  EditMessageDialog,
  checkInKeys,
  useBackdateTarget,
} from "@/features/checkins";
import {
  ClubGoneDialog,
  ClubHeader,
  ClubLoader,
  clubKeys,
  inviteUrl,
  type ClubGoneReason,
} from "@/features/clubs";
import { ClubToday, progressKeys, useClubProgress } from "@/features/progress";
import { MobileTabs, type MobileTab } from "@/components/mobile-tabs";
import { useMediaQuery } from "@/hooks/use-media-query";
import { ReconnectBanner } from "@/components/reconnect-banner";
import { useClubPresenceSync } from "@/hooks/use-club-presence";
import { useClubSocket } from "@/hooks/use-club-socket";
import { useClubStream, useClubStreamEvents, type ClubStreamSignal } from "@/hooks/use-club-stream";
import { useServerToday } from "@/hooks/use-server-today";
import { onSessionExpired } from "@/service/api";
import type { StreamEndReason } from "@/service/club-stream";
import { cn } from "@/lib/utils";
import { formatThaiDate, parseAppDate, thaiWeekdayName } from "@/lib/thai-date";
import type { CheckIn } from "@/types/check-in";

/** Stream events about members leaving: the today card, goal box and member count change (US-5.1 AC5). */
const MEMBER_EVENTS = new Set(["member.left", "member.removed"]);

/**
 * On a phone the check-in button is pinned to the bottom, above the bottom
 * menu (PRD 6.1, 7.2, mobile-club.dc.html); from md up it sits in the header.
 * Once I have checked in, the small "✅ ทำแล้ว" chip goes back to the header.
 */
const PINNED =
  "max-md:fixed max-md:inset-x-0 max-md:bottom-[calc(57px+env(safe-area-inset-bottom))] max-md:z-30 max-md:bg-surface max-md:px-4 max-md:pt-3.5 max-md:pb-3.5 max-md:shadow-[0_-10px_24px_rgb(30_25_20/0.06)] max-md:*:w-full max-md:*:justify-center";

/**
 * Desktop Layout B (PRD 7.2, [C #57]): below 1200px the grid is the same
 * `gap-5` stack the page's `<main>` gave its children, and the left column is
 * `contents` (no box). From 1200px: the left column, then a 340px Chat rail.
 */
const DESKTOP_GRID =
  "flex flex-col gap-5 min-[1200px]:grid min-[1200px]:grid-cols-[minmax(0,1fr)_340px] min-[1200px]:items-stretch";
const DESKTOP_LEFT =
  "contents min-[1200px]:flex min-[1200px]:min-w-0 min-[1200px]:flex-col min-[1200px]:gap-5";
/** The rail stays in view while the left column scrolls, and is never taller than the screen. */
const DESKTOP_RAIL =
  "min-[1200px]:sticky min-[1200px]:top-3.5 min-[1200px]:h-[min(100%,calc(100dvh-28px))]";

type ClubTab = "today" | "activity" | "chat";

/** Phone tabs (PRD 6.1, mobile-club.dc.html). */
const TABS: MobileTab<ClubTab>[] = [
  { id: "today", label: "☀️ วันนี้", panelId: "club-panel-today" },
  { id: "activity", label: "⚡ Activity", panelId: "club-panel-activity" },
  { id: "chat", label: "💬 Chat", panelId: "club-panel-chat" },
];

/**
 * The chat with the club's members named, for "ต้นกำลังพิมพ์…" (task 041). The
 * members come from the progress query the today card already loads, so it
 * costs no request of its own.
 */
function ClubChat({
  clubId,
  inviteLink,
  meId,
}: {
  clubId: string;
  inviteLink: string;
  meId?: string;
}) {
  const { data } = useClubProgress(clubId);
  const members = useMemo(() => data?.members.map((m) => m.member), [data]);
  return <ChatPanel clubId={clubId} inviteLink={inviteLink} meId={meId} members={members} rail />;
}

/**
 * Club page (Look D club.dc.html). Live updates come over the club's SSE
 * stream (F9): events only invalidate queries, the data comes from the API.
 * The club's WebSocket (task 039) stays open alongside for chat (040) and
 * presence (042: dots, "ออนไลน์ X คน", last seen).
 * Losing access while the page is open (left in another tab, removed, club
 * deleted) shows a dialog that leads Home (task 049), whichever of the two
 * hears it first. The activity feed
 * (task 021) keeps itself live from the same stream; the chat (task 040)
 * from the WebSocket. On phones the page has "วันนี้ / Activity / Chat" tabs (PRD 6.1).
 */
export function ClubPage() {
  const { clubId = "" } = useParams();
  const qc = useQueryClient();
  const { data: user } = useSession();
  const { data: today } = useServerToday();
  const day = today ? parseAppDate(today) : null;
  const greeting = day
    ? `สวัสดีวัน${thaiWeekdayName(day)} ${user?.displayName ?? ""} 👋 · ${formatThaiDate(day)}`
    : undefined;
  // A check-in being cancelled or edited from my calendar's popup ([C #42], [C #52]).
  const [cancelling, setCancelling] = useState<{ checkIn: CheckIn; yesterday: boolean } | null>(
    null,
  );
  const [editing, setEditing] = useState<CheckIn | null>(null);
  // "✓ Check-in ย้อนหลัง" in yesterday's box in my calendar ([C #63]): the day the sheet is open for.
  const backdateTarget = useBackdateTarget(clubId);
  const [backdating, setBackdating] = useState<string | null>(null);
  // Access to this club ended while the page was open (keyed by club: the page is reused across clubs).
  const [gone, setGone] = useState<{ clubId: string; reason: ClubGoneReason } | null>(null);
  // Bumped by the "✅ ทำแล้ว" chip to open today's popup in my calendar.
  const [openToday, setOpenToday] = useState(0);
  // Bumped by "✓ Check-in วันนี้" in today's box in my calendar to open the header button's sheet ([C #66]).
  const [checkInRequest, setCheckInRequest] = useState(0);
  const [tab, setTab] = useState<ClubTab>("today");
  // From md up the tabs are hidden and both panels show: plain sections then.
  const wide = useMediaQuery("(min-width: 48rem)");
  const panelRole = (panelId: string) =>
    wide ? {} : { role: "tabpanel", "aria-labelledby": `tab-${panelId}` };
  // After a (re)connect or reset: a load already in flight may have read
  // before the stream subscribed and missed an event, and invalidating alone
  // would join it while the query has no data yet (task 053). Cancel it and
  // load again, as the feed does (task 021).
  const refresh = useCallback(() => {
    for (const queryKey of [clubKeys.all, checkInKeys.all, progressKeys.all]) {
      void qc.cancelQueries({ queryKey }).then(() => qc.invalidateQueries({ queryKey }));
    }
  }, [qc]);
  const onStream = useCallback(
    (signal: ClubStreamSignal) => {
      if (signal.kind === "resync") {
        refresh();
        return;
      }
      if (signal.message.type === "member.joined") {
        // A member joined (task 022): one more in the today card, the goal box and the count.
        void qc.invalidateQueries({ queryKey: progressKeys.all });
        void qc.invalidateQueries({ queryKey: clubKeys.all });
        return;
      }
      if (signal.message.type === "club.updated") {
        // The name, description or emoji changed, or a goal was set or cancelled
        // (task 022): the header and the pending-goal bar (PRD 6.2), and the goal box.
        void qc.invalidateQueries({ queryKey: clubKeys.all });
        void qc.invalidateQueries({ queryKey: progressKeys.all });
        return;
      }
      if (MEMBER_EVENTS.has(signal.message.type)) {
        // About me: access.revoked follows and ends the stream.
        if (memberIdOf(signal.message.data) === user?.id) return;
        void qc.invalidateQueries({ queryKey: progressKeys.all });
        void qc.invalidateQueries({ queryKey: clubKeys.all });
        return;
      }
      if (!signal.message.type.startsWith("checkin.")) return;
      // Someone's check-in changes the today card, the goal box and calendars
      // (US-7.1 AC4); mine (from another tab, E17) also my button and the backdate offer in my calendar.
      void qc.invalidateQueries({ queryKey: progressKeys.all });
      if (memberIdOf(signal.message.data) === user?.id) {
        void qc.invalidateQueries({ queryKey: clubKeys.all });
        void qc.invalidateQueries({ queryKey: checkInKeys.all });
      }
    },
    [qc, refresh, user?.id],
  );
  const onStreamEnd = useCallback(
    (reason: StreamEndReason) => {
      if (reason === "unauthenticated") onSessionExpired();
      else if (reason === "revoked") {
        // Leaving from this tab: the leave dialog shows its toast and goes Home.
        if (qc.isMutating({ mutationKey: clubKeys.leave(clubId) }) > 0) return;
        setGone({ clubId, reason: "revoked" });
      } else if (reason === "club-deleted") setGone({ clubId, reason: "deleted" });
      // Refused when (re)connecting: not a member any more, or the club is
      // gone. The club query gets the same 404 and the page shows "ไม่พบ Club นี้".
      else if (reason === "not-found") void qc.invalidateQueries({ queryKey: clubKeys.all });
      // Must set a new password first: RequireAuth takes over (US-12.1 AC4).
      else void qc.invalidateQueries({ queryKey: authKeys.all });
    },
    [qc, clubId],
  );
  useClubStreamEvents(clubId, onStream);
  const streamStatus = useClubStream(clubId, { onEnd: onStreamEnd });
  // Ends for the same reasons as the stream, so the same handling applies.
  // The reconnect banner follows the stream only: chat shows its own state (task 040).
  useClubSocket(clubId, { onEnd: onStreamEnd });
  // Who is online (task 042): the today card and the goal box read it.
  useClubPresenceSync(clubId);
  const closeDialogs = useCallback(() => {
    setCancelling(null);
    setEditing(null);
  }, []);
  const closeBackdate = useCallback(() => {
    setBackdating(null);
  }, []);
  const cancel = useCallback((checkIn: CheckIn, yesterday: boolean) => {
    setCancelling({ checkIn, yesterday });
  }, []);
  const openTodayPopup = useCallback(() => {
    // Today's popup is in my calendar, on the วันนี้ tab.
    setTab("today");
    setOpenToday((n) => n + 1);
  }, []);
  if (gone?.clubId === clubId) return <ClubGoneDialog clubId={clubId} reason={gone.reason} />;
  return (
    // key: the page is reused across clubs; start the cards and feed afresh so Bump and the feed's "new item" state never carry over.
    <ClubLoader key={clubId} clubId={clubId}>
      {(club) => (
        <>
          <ClubHeader
            club={club}
            greeting={greeting}
            checkIn={
              // Pinned only while there is a check-in to make: the "✅ ทำแล้ว" chip stays in the header.
              <div
                className={cn(
                  club.myCheckIn === null && PINNED,
                  club.myCheckIn === null && tab === "chat" && "max-md:hidden",
                )}
              >
                <CheckInControl
                  clubId={club.id}
                  checkIn={club.myCheckIn}
                  onChanged={refresh}
                  onOpen={openTodayPopup}
                  openRequest={checkInRequest}
                />
              </div>
            }
          />
          <ReconnectBanner status={streamStatus} />
          <MobileTabs label="ส่วนของหน้า Club" tabs={TABS} value={tab} onChange={setTab} />
          {/*
            Layout B ([C #57], PRD 7.2): from 1200px the cards and Activity are the
            left column and Chat a 340px rail on the right. Below that this is the
            same single stack as before (the column adds no box of its own), and on
            a phone the panels are still the tabs.
          */}
          <div className={DESKTOP_GRID}>
            <div className={DESKTOP_LEFT}>
              <div
                id="club-panel-today"
                {...panelRole("club-panel-today")}
                className={tab === "today" ? undefined : "hidden md:block"}
              >
                <ClubToday
                  clubId={club.id}
                  emoji={club.emoji}
                  onCancelCheckIn={cancel}
                  onEditCheckIn={setEditing}
                  openToday={openToday}
                  onCheckInToday={() => {
                    setCheckInRequest((n) => n + 1);
                  }}
                  backdate={
                    backdateTarget
                      ? {
                          date: backdateTarget,
                          onOpen: () => {
                            setBackdating(backdateTarget);
                          },
                        }
                      : undefined
                  }
                />
              </div>
              <div
                id="club-panel-activity"
                {...panelRole("club-panel-activity")}
                className={tab === "activity" ? undefined : "hidden md:block"}
              >
                <ActivityFeed
                  clubId={club.id}
                  inviteLink={inviteUrl(club.inviteToken)}
                  me={user ? { id: user.id, displayName: user.displayName } : undefined}
                />
              </div>
            </div>
            <div
              id="club-panel-chat"
              {...panelRole("club-panel-chat")}
              className={tab === "chat" ? undefined : "hidden md:block"}
            >
              <div className={DESKTOP_RAIL}>
                <ClubChat
                  clubId={club.id}
                  inviteLink={inviteUrl(club.inviteToken)}
                  meId={user?.id}
                />
              </div>
            </div>
          </div>
          {/* Room for the pinned check-in button, so it never covers the last card. */}
          {tab === "chat" || club.myCheckIn !== null ? null : (
            <div aria-hidden="true" className="h-24 md:hidden" />
          )}
          {cancelling ? (
            <CancelCheckInDialog
              clubId={club.id}
              checkIn={cancelling.checkIn}
              yesterday={cancelling.yesterday}
              onClose={closeDialogs}
              onChanged={refresh}
            />
          ) : null}
          {backdating ? (
            <CheckInDialog
              clubId={club.id}
              backdate={backdating}
              onClose={closeBackdate}
              onChanged={refresh}
            />
          ) : null}
          {editing ? (
            <EditMessageDialog
              clubId={club.id}
              checkIn={editing}
              onClose={closeDialogs}
              onChanged={refresh}
            />
          ) : null}
        </>
      )}
    </ClubLoader>
  );
}

function memberIdOf(data: unknown): string | undefined {
  if (typeof data !== "object" || data === null || !("memberId" in data)) return undefined;
  return typeof data.memberId === "string" ? data.memberId : undefined;
}
