import { Link } from "react-router-dom";
import { ctaSecondary } from "../utils/cta";
import { AppPreview } from "./app-preview";
import { Decor } from "@/components/decor";
import { PrimaryCta } from "./primary-cta";

/** Hero: headline + CTAs; the app preview wraps under the text on narrow screens (PRD 7.2). */
export function LandingHero() {
  return (
    <section
      aria-labelledby="landing-title"
      className="relative flex flex-wrap items-center gap-10 overflow-hidden rounded-[30px] bg-sun px-6 py-10 md:min-h-[560px] md:px-12 md:py-14"
    >
      {/* Flowers and leaves (PRD 7.1 M8): they turn and float slowly behind the content. */}
      <Decor
        emoji="🌻"
        motion="bloom"
        offset={4}
        className="-bottom-14 -left-10 text-[180px] opacity-90"
      />
      <Decor
        emoji="🌸"
        motion="bloom"
        offset={9}
        reverse
        className="top-4 right-4 text-[34px] md:top-9 md:right-12 md:text-[56px]"
      />
      <Decor
        emoji="🌼"
        motion="bloom"
        offset={2}
        className="top-[42%] -right-2 text-[40px] opacity-80 md:top-auto md:right-auto md:bottom-7 md:left-[46%] md:text-[46px] md:opacity-100"
      />
      <Decor
        emoji="🍃"
        motion="sway"
        offset={1}
        className="top-[30%] left-[45%] hidden text-[34px] md:block"
      />
      <Decor
        emoji="✨"
        motion="twinkle"
        className="top-[26px] left-[44%] hidden text-[40px] md:block"
      />

      <div className="relative flex min-w-0 flex-[1_1_460px] flex-col gap-6">
        <p className="m-0 self-start rounded-full bg-card px-4 py-2 text-sm font-extrabold">
          <span aria-hidden="true">👫</span> Habit ที่ทำกับคนที่รู้จัก
        </p>
        <h1
          id="landing-title"
          className="m-0 text-[42px] leading-[1.08] font-extrabold tracking-[-0.04em] sm:text-[56px] lg:text-[76px] lg:leading-[1.02]"
        >
          มีคนเห็น
          <br />
          ก็ไม่อยาก
          <span className="ml-2.5 inline-block rounded-[20px] bg-ink-strong px-3 text-sun md:px-[18px]">
            เลิก
          </span>{" "}
          <span aria-hidden="true">👀</span>
        </h1>
        <p className="m-0 max-w-[480px] text-[17px] leading-[1.65] text-warn-ink md:text-[19px]">
          ตั้ง Club ชวนแฟนหรือเพื่อนมาทำ Habit เดียวกัน Check-in แล้วทุกคนเห็นทันที ใครหายไปก็โดนทัก{" "}
          <span aria-hidden="true">😆</span>
        </p>
        <div className="flex flex-wrap gap-3">
          <PrimaryCta to="/register">
            <span aria-hidden="true">🚀</span> เริ่มสร้าง Club
          </PrimaryCta>
          <Link to="/login" className={ctaSecondary}>
            มีบัญชีแล้ว
          </Link>
        </div>
      </div>

      <AppPreview />
    </section>
  );
}
