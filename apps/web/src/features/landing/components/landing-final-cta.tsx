import { Link } from "react-router-dom";
import { cn } from "@/lib/utils";
import { ctaPrimary } from "../utils/cta";

export function LandingFinalCta() {
  return (
    <section
      aria-labelledby="landing-cta-title"
      className="relative flex flex-wrap items-center justify-between gap-6 overflow-hidden rounded-[30px] bg-ink-strong p-8 text-white md:p-12"
    >
      <span
        aria-hidden="true"
        className="pointer-events-none absolute -top-5 right-[30%] text-[120px] leading-none opacity-25"
      >
        🔥
      </span>
      <div className="relative flex flex-col gap-2">
        <h2
          id="landing-cta-title"
          className="m-0 text-[28px] leading-tight font-extrabold tracking-[-0.02em] md:text-[38px]"
        >
          ชวนคนข้าง ๆ มาเริ่มวันนี้ <span aria-hidden="true">💪</span>
        </h2>
        <p className="m-0 text-base text-on-dark-muted">ฟรี · ไม่ต้องติดตั้งแอป · ใช้ได้ทั้งมือถือและคอม</p>
      </div>
      <Link to="/register" className={cn(ctaPrimary, "relative focus-visible:outline-white")}>
        <span aria-hidden="true">🚀</span> สร้าง Club แรก
      </Link>
    </section>
  );
}
