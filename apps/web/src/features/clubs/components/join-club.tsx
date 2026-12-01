import { useEffect, useRef } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";
import { Button, buttonVariants } from "@/components/button";
import { Skeleton } from "@/components/skeleton";
import { toApiError } from "@/service/api-error";
import { useInvitePreview, useJoinClub } from "../api/use-clubs";
import { goalLabel } from "../utils/goal";
import { joinReturnPath } from "../utils/invite";

export interface JoinClubProps {
  token: string;
  signedIn: boolean;
  /** Join without a click (coming back from login/register, US-1.1 AC6). */
  autoJoin: boolean;
}

/** Look D: docs/design/look-d/DailyJoin.dc.html (US-4.3). */
export function JoinClub({ token, signedIn, autoJoin }: JoinClubProps) {
  const preview = useInvitePreview(token);
  const join = useJoinClub();
  const navigate = useNavigate();
  const started = useRef(false);

  const canAutoJoin =
    signedIn && autoJoin && preview.data && !preview.data.isMember && !preview.data.isFull;
  useEffect(() => {
    if (!canAutoJoin || started.current) return;
    started.current = true;
    join.mutate(token, {
      onSuccess: (club) => {
        void navigate(`/clubs/${club.id}`, { replace: true });
      },
    });
  }, [canAutoJoin, join, navigate, token]);

  if (preview.isPending) {
    return (
      <div aria-busy="true" aria-label="กำลังโหลด" className="flex flex-col gap-4">
        <Skeleton className="h-[280px] w-full rounded-frame" />
        <Skeleton className="h-14 w-full rounded-full" />
      </div>
    );
  }
  if (preview.isError) {
    return <InviteProblem message={toApiError(preview.error).message} />;
  }
  const club = preview.data;
  if (signedIn && club.isMember && club.clubId) {
    return <Navigate to={`/clubs/${club.clubId}`} replace />;
  }
  const joinError = join.error ? toApiError(join.error).message : null;
  const back = encodeURIComponent(joinReturnPath(token));

  return (
    <div className="flex flex-col gap-[18px]">
      <section className="relative flex min-h-[280px] flex-col gap-2.5 overflow-hidden rounded-frame bg-sun p-6">
        <span className="text-sm font-bold text-warn-ink">💌 คุณได้รับคำเชิญให้เข้าร่วม</span>
        <h1 className="m-0 text-[34px] leading-tight font-extrabold tracking-tight break-words">
          {club.emoji} {club.name}
        </h1>
        <div className="flex flex-wrap gap-1.5 text-[13px] font-semibold">
          <span className="rounded-full bg-card px-2.5 py-1">🎯 {goalLabel(club.goal)}</span>
          <span className="rounded-full bg-card px-2.5 py-1">
            👥 {club.memberCount}/{club.maxMembers}
          </span>
        </div>
      </section>

      <div className="flex gap-2.5 rounded-panel border-[1.5px] border-dashed border-line bg-card px-4 py-3.5 text-sm leading-relaxed">
        <span aria-hidden="true">👀</span>
        <span>สมาชิกใน Club จะเห็นการ Check-in, Streak และข้อความของคุณ</span>
      </div>

      {club.isFull ? (
        <p role="alert" className="m-0 rounded-input bg-danger-soft px-4 py-3 text-danger-deep">
          Club นี้เต็มแล้ว
        </p>
      ) : null}
      {joinError ? (
        <p role="alert" className="m-0 rounded-input bg-danger-soft px-4 py-3 text-danger-deep">
          {joinError}
        </p>
      ) : null}

      {signedIn ? (
        <Button
          size="lg"
          block
          disabled={club.isFull || join.isPending}
          onClick={() => {
            join.mutate(token, {
              onSuccess: (c) => {
                void navigate(`/clubs/${c.id}`, { replace: true });
              },
            });
          }}
        >
          {join.isPending ? "กำลังเข้าร่วม…" : "เข้าร่วม"}
        </Button>
      ) : (
        <div className="flex flex-col gap-2.5">
          <Link
            to={`/register?next=${back}`}
            aria-disabled={club.isFull}
            className={buttonVariants({ size: "lg", block: true })}
          >
            ✨ สมัครและเข้าร่วม
          </Link>
          <Link
            to={`/login?next=${back}`}
            className={buttonVariants({ intent: "secondary", size: "lg", block: true })}
          >
            มีบัญชีแล้ว — เข้าสู่ระบบ
          </Link>
          <span className="text-center text-[13px] text-muted">
            เข้าสู่ระบบแล้วจะเข้าร่วม Club ให้อัตโนมัติ
          </span>
        </div>
      )}
    </div>
  );
}

function InviteProblem({ message }: { message: string }) {
  return (
    <section className="flex flex-col items-start gap-3 rounded-frame bg-card p-6">
      <span aria-hidden="true" className="text-5xl">
        🔗
      </span>
      <h1 className="m-0 text-2xl font-extrabold">{message}</h1>
      <Link to="/" className={buttonVariants({ intent: "secondary" })}>
        ไปหน้าแรก
      </Link>
    </section>
  );
}
