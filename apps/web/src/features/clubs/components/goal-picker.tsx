import { cn } from "@/lib/utils";
import { clampTarget, GOAL_RANGE, periodUnit, type GoalType } from "../utils/goal";

export interface GoalPickerProps {
  type: GoalType;
  target: number;
  onChange: (goal: { type: GoalType; target: number }) => void;
}

const TYPES: { type: GoalType; label: string }[] = [
  { type: "daily", label: "☀️ ทุกวัน" },
  { type: "weekly", label: "📆 ต่อสัปดาห์" },
  { type: "monthly", label: "🗓️ ต่อเดือน" },
];

/** Goal type + "อย่างน้อย X ครั้ง" stepper (US-3.1 AC3). */
export function GoalPicker({ type, target, onChange }: GoalPickerProps) {
  const { min, max } = GOAL_RANGE[type];
  return (
    <div className="flex flex-col gap-3">
      <div role="radiogroup" aria-label="ประเภทเป้าหมาย" className="grid grid-cols-3 gap-2">
        {TYPES.map((t) => (
          <button
            key={t.type}
            type="button"
            role="radio"
            aria-checked={t.type === type}
            onClick={() => {
              onChange({
                type: t.type,
                target: clampTarget(t.type, t.type === "daily" ? 1 : Math.max(target, 3)),
              });
            }}
            className={cn(
              "min-h-12 rounded-input border-2 px-2 text-sm font-bold",
              t.type === type ? "border-brand bg-brand-soft" : "border-transparent bg-subtle",
            )}
          >
            {t.label}
          </button>
        ))}
      </div>
      {type === "daily" ? (
        <p className="m-0 text-sm text-muted-strong">Check-in ให้ได้ 1 ครั้งทุกวัน</p>
      ) : (
        <div className="flex flex-wrap items-center gap-3 text-[15px] font-semibold">
          <span>อย่างน้อย</span>
          <div className="flex items-center gap-1 rounded-full bg-subtle p-1">
            <button
              type="button"
              aria-label="ลด"
              disabled={target <= min}
              onClick={() => {
                onChange({ type, target: clampTarget(type, target - 1) });
              }}
              className="size-touch rounded-full bg-card text-xl font-bold disabled:opacity-40"
            >
              −
            </button>
            <output
              aria-live="polite"
              aria-label="จำนวนครั้ง"
              className="min-w-8 text-center text-xl font-extrabold"
            >
              {target}
            </output>
            <button
              type="button"
              aria-label="เพิ่ม"
              disabled={target >= max}
              onClick={() => {
                onChange({ type, target: clampTarget(type, target + 1) });
              }}
              className="size-touch rounded-full bg-card text-xl font-bold disabled:opacity-40"
            >
              +
            </button>
          </div>
          <span>ครั้ง / {periodUnit(type)}</span>
        </div>
      )}
      <span className="text-[13px] text-muted">
        ทำวันไหนก็ได้ · Check-in ได้วันละ 1 ครั้ง · ทำเกินเป้าได้ ✨ · สัปดาห์ = 1–7 ครั้ง · เดือน = 1–28 ครั้ง
      </span>
    </div>
  );
}
