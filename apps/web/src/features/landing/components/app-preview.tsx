import { type CSSProperties } from "react";
import { useCountUp } from "@/hooks/use-count-up";
import { useInView } from "@/hooks/use-in-view";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";

const TONES = {
  green: "bg-success-soft text-success-ink",
  blue: "bg-info-soft text-info-ink",
  peach: "bg-peach text-brand-deep",
} as const;

const TODAY = [
  { initial: "ฟ", name: "แฟน", tone: "green", done: true },
  { initial: "ต", name: "ต้น", tone: "blue", done: true },
  { initial: "ม", name: "มายด์", tone: "peach", done: false },
] as const;

/** Where the card in the collage enters and how it bobs (PRD 7.1 M9): out of step with its neighbours. */
const MOTION = {
  run: { enterMs: 0, bobS: 6.4, bobOffsetS: 0 },
  today: { enterMs: 160, bobS: 7.4, bobOffsetS: 2.1 },
  chat: { enterMs: 320, bobS: 6.8, bobOffsetS: 4.3 },
  reactions: { enterMs: 480, bobS: 7.9, bobOffsetS: 1.2 },
} as const;

/** The progress bar fills over this long, from this long after the preview is seen (PRD 7.1 M12). */
const COUNT_DELAY_MS = 500;
const COUNT_STEP_MS = 550;

/**
 * Illustration of the app (club card, today list, chat bubble, reactions) — fixed sample
 * data, so it is hidden from screen readers; the hero text carries the message.
 * Stacked under the text on mobile, Look D's overlapping collage from md up.
 *
 * Motion (PRD 7.1 M9, M12): the first time the collage is on screen the cards rise in one after
 * another and then bob; the run card's bar fills and its number counts up to 2/3. Under reduced
 * motion all of it is simply there, finished.
 */
export function AppPreview() {
  const reduced = useReducedMotion();
  const { ref, inView } = useInView<HTMLDivElement>({ threshold: 0.25, disabled: reduced });
  const count = useCountUp(2, { delayMs: COUNT_DELAY_MS, stepMs: COUNT_STEP_MS, enabled: inView });

  /** Class and timing for one card: invisible until the collage is seen, then it enters and bobs. */
  function card(key: keyof typeof MOTION): { className?: string; style?: CSSProperties } {
    if (reduced) return {};
    if (!inView) return { className: "opacity-0" };
    const m = MOTION[key];
    return {
      className: "animate-card",
      style: {
        animationDuration: `700ms, ${String(m.bobS)}s`,
        animationDelay: `${String(m.enterMs)}ms, ${String(-m.bobOffsetS)}s`,
      },
    };
  }

  const run = card("run");
  const today = card("today");
  const chat = card("chat");
  const reactions = card("reactions");

  return (
    <div
      ref={ref}
      aria-hidden="true"
      data-preview="app"
      className="relative flex min-w-0 flex-[1_1_440px] flex-col gap-4 md:block md:min-h-[440px]"
    >
      <div
        className={cn(
          "flex w-[92%] -rotate-2 flex-col gap-3.5 rounded-[26px] bg-card p-5 shadow-float md:absolute md:top-0 md:left-[4%] md:w-[70%] md:-rotate-3",
          run.className,
        )}
        style={run.style}
      >
        <div className="flex items-center gap-3">
          <span className="flex size-12 items-center justify-center rounded-[15px] bg-sun text-[26px]">
            🏃
          </span>
          <div className="flex flex-col">
            <b className="text-[17px]">วิ่งเช้า 3 กม.</b>
            <span className="text-sm text-muted">🎯 3 ครั้ง/สัปดาห์</span>
          </div>
        </div>
        <span className="text-[40px] leading-none font-extrabold tabular-nums">
          {count}/3 <span className="text-[15px] text-muted">ครั้ง</span>
        </span>
        <div className="h-2.5 rounded-full bg-line-soft">
          <div
            className={cn(
              "h-2.5 w-2/3 origin-left rounded-full bg-brand",
              !reduced && (inView ? "animate-grow-x" : "scale-x-0"),
            )}
            style={
              reduced || !inView ? undefined : { animationDelay: `${String(COUNT_DELAY_MS)}ms` }
            }
          />
        </div>
        <div className="flex flex-wrap gap-1.5">
          <span className="rounded-full bg-subtle px-2.5 py-1 text-sm font-bold">🔥 5 สัปดาห์</span>
          <span className="rounded-full bg-subtle px-2.5 py-1 text-sm font-bold">👥 3/5 คน</span>
        </div>
      </div>

      <div
        className={cn(
          "flex w-[82%] rotate-2 flex-col gap-2.5 self-end rounded-[24px] bg-ink-strong p-4 text-white shadow-float-dark md:absolute md:top-[150px] md:right-0 md:w-[56%] md:rotate-3",
          today.className,
        )}
        style={today.style}
      >
        <span className="text-sm font-bold text-on-dark-muted">วันนี้ใครทำแล้ว</span>
        {TODAY.map((m) => (
          <div key={m.name} className="flex items-center gap-2.5">
            <span
              className={cn(
                "flex size-[34px] items-center justify-center rounded-[11px] font-extrabold",
                TONES[m.tone],
              )}
            >
              {m.initial}
            </span>
            <span className="flex-1">{m.name}</span>
            {m.done ? <span>✅</span> : <span className="text-on-dark-muted">–</span>}
          </div>
        ))}
      </div>

      <div
        className={cn(
          "max-w-full self-start rounded-[22px_22px_22px_6px] bg-card px-[18px] py-3.5 text-base font-semibold shadow-float md:absolute md:bottom-[30px] md:left-0",
          chat.className,
        )}
        style={chat.style}
      >
        💬 แฟน: มายด์ วันนี้ไม่วิ่งเหรอ 👀
      </div>

      <div
        className={cn(
          "self-end rounded-full bg-sage px-[18px] py-3 text-lg font-extrabold text-white shadow-float md:absolute md:right-[8%] md:bottom-0",
          reactions.className,
        )}
        style={reactions.style}
      >
        🔥 👏 💪
      </div>
    </div>
  );
}
