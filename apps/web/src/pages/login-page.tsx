import { Link, Navigate, useNavigate, useSearchParams } from "react-router-dom";
import { AuthSticker, LoginForm, signedInPath, useSession } from "@/features/auth";
import { Decor } from "@/components/decor";
import { useEnter } from "@/hooks/use-enter";
import { usePageVisible } from "@/hooks/use-page-visible";
import { cn } from "@/lib/utils";
import { safeNextPath } from "@/service/api-error";

/**
 * Look D: docs/product/mockups/login.dc.html
 * Motion (task 064, PRD 7.1 M13-M14, [C #64]): flowers and a sticker around the colour panel, both
 * panels rise in once. Nothing moves inside the form; a hidden tab pauses the loops
 * (data-motion-paused, main.css) and reduced motion removes all of it in the components.
 */
export function LoginPage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const session = useSession();
  const visible = usePageVisible();
  const intro = useEnter(0);
  const card = useEnter(130);
  const next = safeNextPath(params.get("next"));

  if (session.data) return <Navigate to={signedInPath(session.data, next)} replace />;

  return (
    <div
      data-motion-paused={visible ? undefined : "true"}
      className="flex flex-wrap gap-3.5 rounded-frame bg-surface p-3.5 shadow-frame"
    >
      <section
        style={intro.style}
        className={cn(
          "relative flex min-h-[260px] flex-[1_1_380px] flex-col gap-4 overflow-hidden rounded-panel bg-ink-strong p-8 text-white md:min-h-[560px]",
          intro.className,
        )}
      >
        <div className="flex items-center gap-2.5">
          <span
            aria-hidden="true"
            className="flex size-[38px] items-center justify-center rounded-xl bg-sun text-xl"
          >
            🌱
          </span>
          <span className="text-lg font-extrabold">Tiny Habit Club</span>
        </div>
        <h2 className="m-0 mt-10 text-[42px] leading-tight font-extrabold tracking-tight">
          ยินดีต้อนรับกลับ 👋
        </h2>
        <p className="m-0 max-w-[320px] text-base leading-relaxed text-on-dark-muted">
          เพื่อนใน Club รอดูคุณ Check-in วันนี้อยู่
        </p>
        <Decor
          emoji="🌻"
          motion="bloom"
          offset={5}
          className="-right-1.5 -bottom-6 hidden text-[180px] md:block"
        />
        <Decor emoji="🌸" motion="bloom" offset={9} reverse className="top-5 right-5 text-5xl" />
        <Decor
          emoji="✨"
          motion="twinkle"
          offset={1}
          className="top-[84px] right-[88px] text-2xl"
        />
        <Decor
          emoji="🍃"
          motion="sway"
          offset={2}
          className="top-[42%] right-10 hidden text-4xl md:block"
        />
        <Decor
          emoji="🌼"
          motion="bloom"
          offset={14}
          className="bottom-7 left-[46%] hidden text-5xl md:block"
        />
        <AuthSticker
          emoji="✅"
          text="ทำแล้ว เมื่อ 06:58 น."
          delayMs={500}
          className="bottom-24 left-8"
        />
      </section>

      <section
        style={card.style}
        className={cn(
          "relative flex flex-[1_1_420px] flex-col justify-center gap-[18px] overflow-hidden rounded-panel bg-card px-6 py-10 md:px-9",
          card.className,
        )}
      >
        <Decor emoji="🌼" motion="bloom" offset={3} className="top-3 right-4 text-3xl" />
        <h1 className="m-0 text-[32px] font-extrabold tracking-tight">เข้าสู่ระบบ</h1>
        <LoginForm
          onSuccess={(user) => {
            void navigate(signedInPath(user, next), { replace: true });
          }}
        />
        <span className="text-center text-sm text-muted">
          ยังไม่มีบัญชี?{" "}
          <Link to={`/register${params.size ? `?${params.toString()}` : ""}`} className="font-bold">
            สมัครสมาชิก
          </Link>
        </span>
      </section>
    </div>
  );
}
