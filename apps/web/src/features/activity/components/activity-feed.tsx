import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/button";
import { PhotoViewer } from "@/components/photo-viewer";
import { Skeleton } from "@/components/skeleton";
import { useToast } from "@/components/toast";
import { useFreshKeys } from "@/hooks/use-fresh-keys";
import { useNow } from "@/hooks/use-now";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";
import { toApiError } from "@/service/api-error";
import type { CheckIn } from "@/types/check-in";
import { useActivityFeed, useActivityLiveUpdates } from "../api/use-activities";
import { liveArrivals } from "../api/feed-sync";
import { useReact } from "../api/use-reactions";
import { isEventActivity } from "../utils/events";
import { feedItems } from "../utils/feed";
import { ActivityEventItem } from "./activity-event-item";
import { ActivityItem } from "./activity-item";
import { ReactionBar } from "./reaction-bar";

export interface ActivityFeedProps {
  clubId: string;
  /** The club's invite link, copied from the empty state (PRD 6.2). */
  inviteLink: string;
  /** Who is looking, so my reaction shows at once under my name (US-8.1 AC3). */
  me?: { id: string; displayName: string };
  /**
   * In the page's grid from 1200px (Layout D, [C #65]): the card fills the
   * cell it is given (as tall as my calendar beside it) and the list scrolls
   * inside under the title. Below 1200px the list keeps its 560px box.
   */
  fill?: boolean;
}

const NOBODY = { id: "", displayName: "" };

/**
 * "⚡ Activity" on the club page (US-9.1, Look D club.dc.html): the club's
 * check-ins, reactions to them (US-8.1) and member and club events newest first, 30 at a time
 * with older ones loaded on scrolling (AC2), kept live from the club's stream (AC3). Shows a skeleton while
 * loading, an invitation in an empty club and the error with a retry (PRD 6.2).
 */
export function ActivityFeed({ clubId, inviteLink, me = NOBODY, fill = false }: ActivityFeedProps) {
  useActivityLiveUpdates(clubId);
  const feed = useActivityFeed(clubId);
  const now = useNow();
  const toast = useToast();
  const react = useReact(clubId, me);
  // The check-in whose photo is open, by its item: the viewer follows the feed (new reactions) and closes with a cancelled check-in.
  const [photoItem, setPhotoItem] = useState<string | null>(null);
  // Check-ins and the club's own events; types this page doesn't know yet are skipped.
  const items = feedItems(feed.data).filter(
    (a) => isEventActivity(a) || (a.type === "checkin" && a.checkIn !== null),
  );
  // M2 (PRD 7.1): items that arrived on top since the last change slide in and
  // are highlighted for about a second; older pages loaded below do not.
  const reduced = useReducedMotion();
  const live = liveArrivals(useQueryClient(), clubId);
  const arrived = useFreshKeys(feed.data === undefined ? undefined : items.map((a) => a.id), {
    leading: true,
  });
  // Only what the stream brought: a reload, resync or reset does not slide anything in.
  const isNews = (id: string) => arrived.has(id) && live.has(id) && !reduced;
  const photo = items.find(
    (a): a is typeof a & { checkIn: CheckIn } => a.id === photoItem && a.checkIn !== null,
  );
  const reactTo = (a: (typeof items)[number]) => (emoji: string | null) => {
    if (a.checkIn) react({ activityId: a.id, checkInId: a.checkIn.id }, emoji);
  };
  const { hasNextPage, isFetching, isFetchingNextPage, isFetchNextPageError, fetchNextPage } = feed;
  // Never cancel a (re)load in flight: it may carry a live change. While one
  // runs this does nothing; the observer below re-arms once it is done.
  const loadOlder = () => {
    void fetchNextPage({ cancelRefetch: false });
  };

  // Scrolling near the end loads the next (older) page.
  const sentinel = useRef<HTMLDivElement>(null);
  const canAutoLoad = hasNextPage && !isFetching && !isFetchNextPageError;
  useEffect(() => {
    const el = sentinel.current;
    if (!el || !canAutoLoad || typeof IntersectionObserver === "undefined") return;
    const io = new IntersectionObserver(
      (entries) => {
        if (entries.some((e) => e.isIntersecting)) void fetchNextPage({ cancelRefetch: false });
      },
      { rootMargin: "200px" },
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
  if (feed.isPending) {
    body = (
      <div aria-busy="true" aria-label="กำลังโหลด Activity" className="flex flex-col gap-4">
        {[0, 1, 2].map((i) => (
          <div key={i} className="flex gap-3">
            <Skeleton className="size-8 shrink-0 rounded-full" />
            <div className="flex flex-1 flex-col gap-2">
              <Skeleton className="h-3.5 w-2/3" />
              <Skeleton className="h-3.5 w-1/2" />
            </div>
          </div>
        ))}
      </div>
    );
  } else if (feed.data === undefined) {
    // Failed before anything loaded (a failed older page or refetch keeps what is shown).
    body = (
      <div role="alert" className="flex flex-col items-start gap-3">
        <p className="m-0 text-sm">โหลด Activity ไม่สำเร็จ: {toApiError(feed.error).message}</p>
        <Button
          size="sm"
          intent="secondary"
          onClick={() => {
            void feed.refetch();
          }}
        >
          ลองใหม่
        </Button>
      </div>
    );
  } else if (items.length === 0) {
    body = (
      <div className="flex flex-col items-start gap-3">
        <p className="m-0 text-sm text-muted-strong">ยังไม่มีใคร Check-in — เริ่มเป็นคนแรกเลย!</p>
        <Button size="sm" intent="secondary" onClick={copyInvite}>
          🔗 คัดลอก Invite Link
        </Button>
      </div>
    );
  } else {
    body = (
      <>
        <ul aria-label="รายการ Activity" className="m-0 flex list-none flex-col gap-1 p-0">
          {items.map((a) =>
            isEventActivity(a) ? (
              <ActivityEventItem key={a.id} activity={a} now={now} fresh={isNews(a.id)} />
            ) : (
              <ActivityItem
                key={a.id}
                clubId={clubId}
                activity={a as typeof a & { checkIn: CheckIn }}
                now={now}
                fresh={isNews(a.id)}
                onOpenPhoto={(item) => {
                  setPhotoItem(item.id);
                }}
                onReact={reactTo(a)}
              />
            ),
          )}
        </ul>
        <div ref={sentinel} aria-hidden="true" />
        {isFetchingNextPage ? (
          <div aria-busy="true" aria-label="กำลังโหลดรายการเก่ากว่า" className="flex gap-3">
            <Skeleton className="size-8 shrink-0 rounded-full" />
            <Skeleton className="h-3.5 flex-1" />
          </div>
        ) : isFetchNextPageError ? (
          <div role="alert" className="flex flex-wrap items-center gap-3">
            <p className="m-0 text-sm">โหลดรายการเก่ากว่าไม่สำเร็จ</p>
            <Button size="sm" intent="secondary" onClick={loadOlder}>
              ลองใหม่
            </Button>
          </div>
        ) : hasNextPage ? (
          <Button size="sm" intent="ghost" className="self-center" onClick={loadOlder}>
            ดูรายการเก่ากว่า
          </Button>
        ) : null}
      </>
    );
  }

  return (
    <section
      aria-labelledby="activity-title"
      className={cn(
        "flex flex-col gap-3 rounded-card border-[1.5px] border-dashed border-line bg-card p-[22px]",
        fill && "min-[1200px]:h-full min-[1200px]:min-h-0",
      )}
    >
      <h2 id="activity-title" className="m-0 text-[15px] font-bold">
        ⚡ Activity
      </h2>
      <div
        className={cn(
          "flex flex-col gap-3 md:max-h-[560px] md:overflow-y-auto md:pr-1",
          fill &&
            "min-[1200px]:max-h-none min-[1200px]:min-h-0 min-[1200px]:flex-1 min-[1200px]:overflow-y-auto",
        )}
      >
        {body}
      </div>
      {photo ? (
        <PhotoViewer
          clubId={clubId}
          checkIn={photo.checkIn}
          author={photo.actor.displayName}
          footer={
            <ReactionBar
              reactions={photo.reactions}
              myReaction={photo.myReaction}
              onReact={reactTo(photo)}
            />
          }
          onClose={() => {
            setPhotoItem(null);
          }}
        />
      ) : null}
    </section>
  );
}
