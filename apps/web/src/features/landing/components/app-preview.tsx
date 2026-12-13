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

/**
 * Illustration of the app (club card, today list, chat bubble, reactions) — fixed sample
 * data, so it is hidden from screen readers; the hero text carries the message.
 * Stacked under the text on mobile, Look D's overlapping collage from md up.
 */
export function AppPreview() {
  return (
    <div
      aria-hidden="true"
      className="relative flex min-w-0 flex-[1_1_440px] flex-col gap-4 md:block md:min-h-[440px]"
    >
      <div className="flex w-[92%] -rotate-2 flex-col gap-3.5 rounded-[26px] bg-card p-5 shadow-float md:absolute md:top-0 md:left-[4%] md:w-[70%] md:-rotate-3">
        <div className="flex items-center gap-3">
          <span className="flex size-12 items-center justify-center rounded-[15px] bg-sun text-[26px]">
            🏃
          </span>
          <div className="flex flex-col">
            <b className="text-[17px]">วิ่งเช้า 3 กม.</b>
            <span className="text-sm text-muted">🎯 3 ครั้ง/สัปดาห์</span>
          </div>
        </div>
        <span className="text-[40px] leading-none font-extrabold">
          2/3 <span className="text-[15px] text-muted">ครั้ง</span>
        </span>
        <div className="h-2.5 rounded-full bg-line-soft">
          <div className="h-2.5 w-2/3 rounded-full bg-brand" />
        </div>
        <div className="flex flex-wrap gap-1.5">
          <span className="rounded-full bg-subtle px-2.5 py-1 text-sm font-bold">🔥 5 สัปดาห์</span>
          <span className="rounded-full bg-subtle px-2.5 py-1 text-sm font-bold">👥 3/5 คน</span>
        </div>
      </div>

      <div className="flex w-[82%] rotate-2 flex-col gap-2.5 self-end rounded-[24px] bg-ink-strong p-4 text-white shadow-float-dark md:absolute md:top-[150px] md:right-0 md:w-[56%] md:rotate-3">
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

      <div className="max-w-full self-start rounded-[22px_22px_22px_6px] bg-card px-[18px] py-3.5 text-base font-semibold shadow-float md:absolute md:bottom-[30px] md:left-0">
        💬 แฟน: มายด์ วันนี้ไม่วิ่งเหรอ 👀
      </div>

      <div className="self-end rounded-full bg-sage px-[18px] py-3 text-lg font-extrabold text-white shadow-float md:absolute md:right-[8%] md:bottom-0">
        🔥 👏 💪
      </div>
    </div>
  );
}
