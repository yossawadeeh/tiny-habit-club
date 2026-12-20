import { Link, Navigate, useNavigate, useSearchParams } from "react-router-dom";
import { AuthSticker, RegisterForm, useSession } from "@/features/auth";
import { Decor } from "@/components/decor";
import { useEnter } from "@/hooks/use-enter";
import { usePageVisible } from "@/hooks/use-page-visible";
import { cn } from "@/lib/utils";
import { safeNextPath } from "@/service/api-error";

/**
 * Look D: docs/product/mockups/register.dc.html (invite panel added in task 010).
 * Motion (task 064, PRD 7.1 M13-M14, [C #64]): like the login page but set out differently; the
 * shoe bobs, flowers turn, both panels rise in once. Nothing moves inside the form.
 */
export function RegisterPage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const session = useSession();
  const visible = usePageVisible();
  const intro = useEnter(0);
  const card = useEnter(130);
  const next = safeNextPath(params.get("next"));

  if (session.data) return <Navigate to={next} replace />;

  return (
    <div
      data-motion-paused={visible ? undefined : "true"}
      className="flex flex-wrap gap-3.5 rounded-frame bg-surface p-3.5 shadow-frame"
    >
      <section
        style={intro.style}
        className={cn(
          "relative flex min-h-[220px] flex-[1_1_380px] flex-col gap-[18px] overflow-hidden rounded-panel bg-sun p-8 md:min-h-[620px]",
          intro.className,
        )}
      >
        <div className="flex items-center gap-2.5">
          <span
            aria-hidden="true"
            className="flex size-[38px] items-center justify-center rounded-xl bg-card text-xl"
          >
            🌱
          </span>
          <span className="text-lg font-extrabold">Tiny Habit Club</span>
        </div>
        <h2 className="m-0 mt-8 text-[40px] leading-tight font-extrabold tracking-tight">
          ทำ Habit ไปด้วยกัน 👫
        </h2>
        <p className="m-0 max-w-[320px] text-[15px] leading-relaxed text-warn-ink">
          สร้าง Club ชวนเพื่อนด้วยลิงก์เดียว แล้ว Check-in ให้กันเห็นทุกวัน
        </p>
        <Decor
          emoji="👟"
          motion="float"
          offset={2}
          className="-right-2.5 -bottom-8 hidden text-[200px] md:block"
        />
        <Decor emoji="🌻" motion="bloom" offset={7} className="top-4 right-4 text-5xl" />
        <Decor
          emoji="✨"
          motion="twinkle"
          offset={2}
          className="top-[78px] right-[84px] text-2xl"
        />
        <Decor
          emoji="🌸"
          motion="bloom"
          offset={12}
          reverse
          className="bottom-8 left-8 hidden text-5xl md:block"
        />
        <Decor
          emoji="🍃"
          motion="sway"
          offset={4}
          className="top-[46%] right-[42%] hidden text-4xl md:block"
        />
        <AuthSticker emoji="🔥" text="Streak 7 วัน" delayMs={500} className="bottom-28 left-1/3" />
      </section>

      <section
        style={card.style}
        className={cn(
          "relative flex flex-[1_1_420px] flex-col gap-[18px] overflow-hidden rounded-panel bg-card px-6 py-9 md:px-9",
          card.className,
        )}
      >
        <Decor emoji="🍃" motion="sway" offset={1} className="top-3 right-4 text-3xl" />
        <h1 className="m-0 text-[32px] font-extrabold tracking-tight">สมัครสมาชิก ✨</h1>
        <RegisterForm
          onSuccess={() => {
            void navigate(next, { replace: true });
          }}
        />
        <span className="text-center text-sm text-muted">
          มีบัญชีแล้ว?{" "}
          <Link to={`/login${params.size ? `?${params.toString()}` : ""}`} className="font-bold">
            เข้าสู่ระบบ
          </Link>
        </span>
      </section>
    </div>
  );
}
