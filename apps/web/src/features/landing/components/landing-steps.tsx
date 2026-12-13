import { cn } from "@/lib/utils";

const STEPS = [
  { icon: "🌱", title: "สร้าง Club", hint: "เลือก Emoji และเป้า", accent: false },
  { icon: "🔗", title: "ส่งลิงก์ชวนเพื่อน", hint: "กดแล้วเข้าได้เลย", accent: false },
  { icon: "✅", title: "Check-in ทุกครั้ง", hint: "แล้วดู Streak โต", accent: true },
] as const;

export function LandingSteps() {
  return (
    <section
      aria-labelledby="landing-steps-title"
      className="flex flex-wrap items-center gap-5 rounded-frame bg-card p-6 md:p-[30px]"
    >
      <h2
        id="landing-steps-title"
        className="m-0 flex-[1_1_220px] text-[30px] leading-tight font-extrabold tracking-[-0.02em]"
      >
        เริ่มได้ใน
        <br />3 ขั้นตอน
      </h2>
      <ol className="m-0 grid min-w-0 flex-[3_1_600px] list-none grid-cols-[repeat(auto-fit,minmax(180px,1fr))] gap-3.5 p-0">
        {STEPS.map((step, i) => (
          <li key={step.title} className="flex items-center gap-3">
            <span
              aria-hidden="true"
              className={cn(
                "flex size-12 shrink-0 items-center justify-center rounded-full text-xl font-extrabold text-white",
                step.accent ? "bg-brand" : "bg-ink-strong",
              )}
            >
              {i + 1}
            </span>
            <span className="flex flex-col text-base font-bold">
              <span>
                <span aria-hidden="true">{step.icon}</span> {step.title}
              </span>
              <span className="text-sm font-medium text-muted">{step.hint}</span>
            </span>
          </li>
        ))}
      </ol>
    </section>
  );
}
