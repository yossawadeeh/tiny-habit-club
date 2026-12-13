import { type ReactNode } from "react";
import { cn } from "@/lib/utils";

interface FeatureCardProps {
  icon: string;
  title: string;
  body: string;
  className: string;
  bodyClassName: string;
  /** Sample visual at the bottom of the card; decorative only. */
  extra?: ReactNode;
}

function FeatureCard({ icon, title, body, className, bodyClassName, extra }: FeatureCardProps) {
  return (
    <li
      className={cn(
        "relative flex min-h-[260px] flex-col gap-2.5 overflow-hidden rounded-frame p-[26px]",
        className,
      )}
    >
      <span aria-hidden="true" className="text-[44px] leading-tight">
        {icon}
      </span>
      <h2 className="m-0 text-2xl leading-tight font-extrabold tracking-[-0.01em]">{title}</h2>
      <p className={cn("m-0 text-[15px] leading-relaxed", bodyClassName)}>{body}</p>
      {extra}
    </li>
  );
}

const chip = "rounded-full px-3 py-1 text-sm font-bold";

const MEMBERS = [
  { label: "ม", tone: "bg-peach text-brand-deep" },
  { label: "ฟ", tone: "bg-success-soft text-success-ink" },
  { label: "ต", tone: "bg-info-soft text-info-ink" },
  { label: "+27", tone: "bg-sun text-ink text-sm" },
] as const;

/** Look D bento: what the app does, one card per core idea. */
export function LandingFeatures() {
  return (
    <ul className="m-0 grid list-none grid-cols-[repeat(auto-fit,minmax(min(280px,100%),1fr))] gap-4 p-0">
      <FeatureCard
        icon="🎯"
        title="ตั้งเป้าแบบชีวิตจริง"
        body="ทุกวัน, 3 ครั้งต่อสัปดาห์ หรือ 8 ครั้งต่อเดือน วันนี้ไม่ว่างก็ไปทำพรุ่งนี้ได้"
        className="bg-ink-strong text-white"
        bodyClassName="text-on-dark-muted"
        extra={
          <div aria-hidden="true" className="mt-auto flex flex-wrap gap-1.5">
            <span className={cn(chip, "bg-ink-raised")}>☀️ ทุกวัน</span>
            <span className={cn(chip, "bg-apricot text-ink-strong")}>📆 ต่อสัปดาห์</span>
            <span className={cn(chip, "bg-ink-raised")}>🗓️ ต่อเดือน</span>
          </div>
        }
      />
      <FeatureCard
        icon="🔗"
        title="ชวนเพื่อนด้วยลิงก์เดียว"
        body="ส่งลิงก์ทาง LINE เพื่อนกดแล้วเข้า Club ได้เลย สูงสุด 30 คน"
        className="border-[1.5px] border-dashed border-line bg-card"
        bodyClassName="text-muted"
        extra={
          <div aria-hidden="true" className="mt-auto flex">
            {MEMBERS.map((m, i) => (
              <span
                key={m.label}
                className={cn(
                  "flex size-10 items-center justify-center rounded-[13px] border-[3px] border-card font-extrabold",
                  i > 0 && "-ml-2.5",
                  m.tone,
                )}
              >
                {m.label}
              </span>
            ))}
          </div>
        }
      />
      <FeatureCard
        icon="📸"
        title="Check-in พร้อมรูป"
        body="ถ่ายรูปหลังทำเสร็จ เพื่อนเห็นทันที กด 🔥 ให้กำลังใจกัน"
        className="bg-sage text-white"
        bodyClassName="text-white"
        extra={
          <span
            aria-hidden="true"
            className="pointer-events-none absolute right-3.5 bottom-1.5 text-[80px] leading-none"
          >
            🌅
          </span>
        }
      />
      <FeatureCard
        icon="💬"
        title="คุยกันใน Club"
        body="แชตกลุ่มของ Club เห็นใครออนไลน์อยู่ ชวนกันทำได้ทันที"
        className="bg-peach"
        bodyClassName="text-brand-deep"
        extra={
          <div
            aria-hidden="true"
            className="mt-auto self-start rounded-[18px_18px_18px_4px] bg-card px-3.5 py-2.5 text-sm font-semibold"
          >
            ใครวิ่งแถวสวนลุมบ้าง 🌳
          </div>
        }
      />
    </ul>
  );
}
