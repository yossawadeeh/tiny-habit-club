import { useReveal } from "@/hooks/use-reveal";
import { cn } from "@/lib/utils";
import { Decor } from "@/components/decor";
import { PrimaryCta } from "./primary-cta";

export function LandingFinalCta() {
  const text = useReveal<HTMLDivElement>();
  const button = useReveal<HTMLDivElement>(160);
  return (
    <section
      aria-labelledby="landing-cta-title"
      className="relative flex flex-wrap items-center justify-between gap-6 overflow-hidden rounded-[30px] bg-ink-strong p-8 text-white md:p-12"
    >
      <Decor emoji="🔥" motion="flicker" className="-top-5 right-[30%] text-[120px] opacity-25" />
      <Decor
        emoji="🌸"
        motion="bloom"
        offset={6}
        className="-bottom-3 left-[52%] hidden text-[64px] opacity-40 md:block"
      />
      <Decor
        emoji="🌼"
        motion="bloom"
        offset={11}
        reverse
        className="right-4 bottom-4 text-[34px] opacity-60 md:top-3 md:right-[20%] md:bottom-auto md:text-[46px]"
      />
      <Decor
        emoji="🌱"
        motion="sway"
        offset={3}
        className="top-2 left-3 hidden text-[38px] opacity-70 md:block"
      />
      <div
        ref={text.ref}
        className={cn("relative flex flex-col gap-2", text.className)}
        style={text.style}
      >
        <h2
          id="landing-cta-title"
          className="m-0 text-[28px] leading-tight font-extrabold tracking-[-0.02em] md:text-[38px]"
        >
          ชวนคนข้าง ๆ มาเริ่มวันนี้ <span aria-hidden="true">💪</span>
        </h2>
        <p className="m-0 text-base text-on-dark-muted">ไม่ต้องติดตั้งแอป · ใช้ได้ทั้งมือถือและคอม</p>
      </div>
      <div ref={button.ref} className={cn("relative", button.className)} style={button.style}>
        <PrimaryCta to="/register" className="focus-visible:outline-white">
          <span aria-hidden="true">🚀</span> สร้าง Club แรก
        </PrimaryCta>
      </div>
    </section>
  );
}
