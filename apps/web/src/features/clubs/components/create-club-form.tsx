import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm, useWatch } from "react-hook-form";
import { Link } from "react-router-dom";
import { Button, buttonVariants } from "@/components/button";
import { TextField } from "@/components/text-field";
import { toApiError } from "@/service/api-error";
import type { Club } from "../api/clubs-api";
import { useCreateClub, useMyClubs } from "../api/use-clubs";
import { DEFAULT_CLUB_EMOJI } from "../utils/club-emojis";
import { clubSchema, type ClubForm } from "../utils/club-schema";
import { goalLabel, periodUnit } from "../utils/goal";
import { EmojiPicker } from "./emoji-picker";
import { GoalPicker } from "./goal-picker";

export interface CreateClubFormProps {
  onCreated: (club: Club) => void;
}

/** Look D: docs/design/look-d/DailyCreateClub.dc.html (US-3.1). */
export function CreateClubForm({ onCreated }: CreateClubFormProps) {
  const create = useCreateClub();
  const myClubs = useMyClubs();
  const {
    register,
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<ClubForm>({
    resolver: zodResolver(clubSchema),
    defaultValues: {
      emoji: DEFAULT_CLUB_EMOJI,
      name: "",
      description: "",
      goalType: "weekly",
      goalTarget: 3,
    },
  });
  const [emoji, name, goalType, goalTarget] = useWatch({
    control,
    name: ["emoji", "name", "goalType", "goalTarget"],
  });
  const apiError = create.error ? toApiError(create.error) : null;

  return (
    <div className="flex flex-wrap items-start gap-5">
      <form
        noValidate
        className="flex flex-[999_1_520px] flex-col gap-6 rounded-card border-[1.5px] border-dashed border-line bg-card p-6"
        onSubmit={(e) => {
          void handleSubmit((values) => {
            create.mutate(values, { onSuccess: onCreated });
          })(e);
        }}
      >
        {apiError ? (
          <div
            role="alert"
            className="rounded-input bg-danger-soft px-3.5 py-3 text-sm text-danger-deep"
          >
            ⚠️ {apiError.message}
          </div>
        ) : null}
        <div className="flex flex-col gap-2">
          <span className="text-sm font-bold">เลือก Emoji ประจำ Club</span>
          <Controller
            control={control}
            name="emoji"
            render={({ field }) => <EmojiPicker value={field.value} onChange={field.onChange} />}
          />
        </div>
        <TextField
          label="Habit ที่จะทำ (ชื่อ Club)"
          placeholder="เช่น วิ่งเช้า 3 กม."
          hint="1–50 ตัวอักษร"
          error={errors.name?.message}
          {...register("name")}
        />
        <div className="flex flex-col gap-[7px]">
          <label htmlFor="club-description" className="text-sm font-bold">
            คำอธิบาย <span className="font-normal text-muted">(ไม่บังคับ)</span>
          </label>
          <textarea
            id="club-description"
            rows={3}
            aria-invalid={errors.description ? true : undefined}
            className="w-full resize-y rounded-input border-[1.5px] border-transparent bg-subtle px-4 py-3 text-[15px] outline-none focus-visible:border-ink-strong"
            {...register("description")}
          />
          {errors.description ? (
            <span className="text-[13px] text-danger-ink">⚠️ {errors.description.message}</span>
          ) : null}
        </div>
        <fieldset className="m-0 flex flex-col gap-3 border-0 p-0">
          <legend className="mb-3 p-0 text-sm font-bold">🎯 เป้าหมาย</legend>
          <Controller
            control={control}
            name="goalTarget"
            render={({ field }) => (
              <Controller
                control={control}
                name="goalType"
                render={({ field: typeField }) => (
                  <GoalPicker
                    type={typeField.value}
                    target={field.value}
                    onChange={(g) => {
                      typeField.onChange(g.type);
                      field.onChange(g.target);
                    }}
                  />
                )}
              />
            )}
          />
        </fieldset>
        <div className="flex gap-2.5 rounded-[14px] bg-warn-soft px-3.5 py-3 text-[13px] leading-normal text-warn-ink">
          <span aria-hidden="true">💡</span>
          <span>
            <b>เปลี่ยนเป้าได้ภายหลัง</b> โดยมีผลตั้งแต่รอบถัดไป · ชื่อ คำอธิบาย และ Emoji แก้ได้ทันที
          </span>
        </div>
        <div className="flex flex-wrap justify-end gap-2.5">
          <Link to="/home" className={buttonVariants({ intent: "secondary" })}>
            ยกเลิก
          </Link>
          <Button type="submit" disabled={create.isPending}>
            {create.isPending ? "กำลังสร้าง…" : "🚀 สร้าง Club"}
          </Button>
        </div>
      </form>

      <aside aria-label="ตัวอย่างการ์ด" className="flex flex-[1_1_280px] flex-col gap-4">
        <span className="text-sm font-bold">👀 ตัวอย่างการ์ด</span>
        <div className="relative flex flex-col gap-2 overflow-hidden rounded-card bg-sun p-6">
          <span className="text-xl font-extrabold break-words">
            {emoji} {name.trim() || "ชื่อ Club"}
          </span>
          <span className="text-sm font-semibold text-warn-ink">
            🎯 {goalLabel({ type: goalType, target: goalTarget })}
          </span>
          <span className="text-sm text-warn-ink">
            🔥 Streak 0 {periodUnit(goalType)} · 👥 1/30
          </span>
        </div>
        <div className="flex flex-col gap-1.5 rounded-card bg-ink-strong p-5 text-white">
          <b>🔗 ขั้นต่อไป: ชวนเพื่อน</b>
          <span className="text-sm text-on-dark-muted">
            หลังสร้างเสร็จ คุณจะได้ Invite Link ไว้ส่งให้เพื่อน กดแล้วเข้าได้ทันที
          </span>
          {myClubs.data ? (
            <span className="text-[13px] text-on-dark-muted">
              คุณอยู่ {myClubs.data.clubs.length}/{myClubs.data.maxClubs} Club
            </span>
          ) : null}
        </div>
      </aside>
    </div>
  );
}
