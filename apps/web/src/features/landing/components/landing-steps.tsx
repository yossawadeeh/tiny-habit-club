import { useReveal } from "@/hooks/use-reveal";
import { cn } from "@/lib/utils";

const STEPS = [
  { icon: "🌱", title: "สร้าง Club", hint: "เลือก Emoji และเป้า", accent: false },
  { icon: "🔗", title: "ส่งลิงก์ชวนเพื่อน", hint: "กดแล้วเข้าได้เลย", accent: false },
  { icon: "✅", title: "Check-in ทุกครั้ง", hint: "แล้วดู Streak โต", accent: true },
] as const;

function Step({ step, index }: { step: (typeof STEPS)[number]; index: number }) {
  // The three steps come in one after another (PRD 7.1 M10).
  const reveal = useReveal<HTMLLIElement>(140 + index * 130);
  return (
    <li
      ref={reveal.ref}
      style={reveal.style}
      className={cn("flex items-center gap-3", reveal.className)}
    >
      <span
        aria-hidden="true"
        className={cn(
          "flex size-12 shrink-0 items-center justify-center rounded-full text-xl font-extrabold text-white",
          step.accent ? "bg-brand" : "bg-ink-strong",
        )}
      >
        {index + 1}
      </span>
      <span className="flex flex-col text-base font-bold">
        <span>
          <span aria-hidden="true">{step.icon}</span> {step.title}
        </span>
        <span className="text-sm font-medium text-muted">{step.hint}</span>
      </span>
    </li>
  );
}

export function LandingSteps() {
  const heading = useReveal<HTMLHeadingElement>();
  return (
    <section
      aria-labelledby="landing-steps-title"
      className="flex flex-wrap items-center gap-5 rounded-frame bg-card p-6 md:p-[30px]"
    >
      <h2
        id="landing-steps-title"
        ref={heading.ref}
        style={heading.style}
        className={cn(
          "m-0 flex-[1_1_220px] text-[30px] leading-tight font-extrabold tracking-[-0.02em]",
          heading.className,
        )}
      >
        เริ่มได้ใน
        <br />3 ขั้นตอน
      </h2>
      <ol className="m-0 grid min-w-0 flex-[3_1_600px] list-none grid-cols-[repeat(auto-fit,minmax(180px,1fr))] gap-3.5 p-0">
        {STEPS.map((step, i) => (
          <Step key={step.title} step={step} index={i} />
        ))}
      </ol>
    </section>
  );
}
