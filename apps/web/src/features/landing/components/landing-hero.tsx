import { Link } from "react-router-dom";
import { ctaPrimary, ctaSecondary } from "../utils/cta";
import { AppPreview } from "./app-preview";

/** Hero: headline + CTAs; the app preview wraps under the text on narrow screens (PRD 7.2). */
export function LandingHero() {
  return (
    <section
      aria-labelledby="landing-title"
      className="relative flex flex-wrap items-center gap-10 overflow-hidden rounded-[30px] bg-sun px-6 py-10 md:min-h-[560px] md:px-12 md:py-14"
    >
      <span
        aria-hidden="true"
        className="pointer-events-none absolute -bottom-10 -left-[30px] text-[180px] leading-none opacity-90"
      >
        🌻
      </span>
      <span
        aria-hidden="true"
        className="pointer-events-none absolute top-[26px] left-[44%] hidden text-[40px] leading-none md:block"
      >
        ✨
      </span>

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
          <Link to="/register" className={ctaPrimary}>
            <span aria-hidden="true">🚀</span> เริ่มสร้าง Club ฟรี
          </Link>
          <Link to="/login" className={ctaSecondary}>
            มีบัญชีแล้ว
          </Link>
        </div>
      </div>

      <AppPreview />
    </section>
  );
}
