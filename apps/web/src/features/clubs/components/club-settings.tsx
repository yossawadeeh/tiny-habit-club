import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { useToast } from "@/components/toast";
import { toApiError } from "@/service/api-error";
import type { Club } from "../api/clubs-api";
import { useChangeGoal, useUpdateClub } from "../api/use-clubs";
import { clubInfoSchema, type ClubInfoForm } from "../utils/club-schema";
import { goalLabelWithIcon, type GoalType } from "../utils/goal";
import { ClubMembers } from "./club-members";
import { EmojiPicker } from "./emoji-picker";
import { GoalPicker } from "./goal-picker";
import { InviteLinkCard } from "./invite-link-card";
import { PendingGoalBanner } from "./pending-goal-banner";

export interface ClubSettingsProps {
  club: Club;
}

const card =
  "flex flex-col gap-5 rounded-card border-[1.5px] border-dashed border-line bg-card p-6";

/** Owner settings: info (immediate), goal (next period), link and members. Look D DailyClubSettings, US-3.2, US-5.2. */
export function ClubSettings({ club }: ClubSettingsProps) {
  return (
    <div className="flex max-w-[720px] flex-col gap-5">
      <ClubInfoSection club={club} />
      <ClubGoalSection club={club} />
      <InviteLinkCard club={club} />
      <ClubMembers club={club} />
      <p className="m-0 flex gap-2 rounded-[14px] bg-warn-soft px-3.5 py-3 text-[13px] leading-normal text-warn-ink">
        <span aria-hidden="true">💡</span>
        <span>Owner ออกจาก Club ไม่ได้ ถ้าไม่อยากอยู่ต่อ ให้ลบ Club แทน</span>
      </p>
    </div>
  );
}

function ClubInfoSection({ club }: ClubSettingsProps) {
  const toast = useToast();
  const update = useUpdateClub(club.id);
  const {
    register,
    control,
    handleSubmit,
    reset,
    formState: { errors, isDirty },
  } = useForm<ClubInfoForm>({
    resolver: zodResolver(clubInfoSchema),
    defaultValues: { emoji: club.emoji, name: club.name, description: club.description ?? "" },
  });
  return (
    <form
      noValidate
      aria-labelledby="club-info-title"
      className={card}
      onSubmit={(e) => {
        void handleSubmit((values) => {
          update.mutate(values, {
            onSuccess: (c) => {
              reset({ emoji: c.emoji, name: c.name, description: c.description ?? "" });
              toast.show("บันทึกแล้ว");
            },
          });
        })(e);
      }}
    >
      <h2 id="club-info-title" className="m-0 text-lg font-extrabold">
        📝 ข้อมูล Club
      </h2>
      {update.error ? (
        <div
          role="alert"
          className="rounded-input bg-danger-soft px-3.5 py-3 text-sm text-danger-deep"
        >
          ⚠️ {toApiError(update.error).message}
        </div>
      ) : null}
      <div className="flex flex-col gap-2">
        <span className="text-sm font-bold">Emoji ประจำ Club</span>
        <Controller
          control={control}
          name="emoji"
          render={({ field }) => <EmojiPicker value={field.value} onChange={field.onChange} />}
        />
      </div>
      <TextField
        label="ชื่อ Club"
        hint="1–50 ตัวอักษร"
        error={errors.name?.message}
        {...register("name")}
      />
      <div className="flex flex-col gap-[7px]">
        <label htmlFor="settings-description" className="text-sm font-bold">
          คำอธิบาย <span className="font-normal text-muted">(ไม่บังคับ)</span>
        </label>
        <textarea
          id="settings-description"
          rows={3}
          className="w-full resize-y rounded-input border-[1.5px] border-transparent bg-subtle px-4 py-3 text-[15px] outline-none focus-visible:border-ink-strong"
          {...register("description")}
        />
        {errors.description ? (
          <span className="text-[13px] text-danger-ink">⚠️ {errors.description.message}</span>
        ) : null}
      </div>
      <Button type="submit" className="self-end" disabled={!isDirty || update.isPending}>
        {update.isPending ? "กำลังบันทึก…" : "บันทึก"}
      </Button>
    </form>
  );
}

function ClubGoalSection({ club }: ClubSettingsProps) {
  const toast = useToast();
  const change = useChangeGoal(club.id);
  const shown = club.pendingGoal ?? club.goal;
  const [goal, setGoal] = useState<{ type: GoalType; target: number }>({
    type: shown.type,
    target: shown.target,
  });
  const unchanged = goal.type === shown.type && goal.target === shown.target;

  return (
    <section aria-labelledby="club-goal-title" className={card}>
      <h2 id="club-goal-title" className="m-0 text-lg font-extrabold">
        🎯 เป้าหมาย
      </h2>
      <p className="m-0 text-sm">
        ตอนนี้: <b>{goalLabelWithIcon(club.goal)}</b>
      </p>
      {club.pendingGoal ? <PendingGoalBanner pending={club.pendingGoal} /> : null}
      {change.error ? (
        <div
          role="alert"
          className="rounded-input bg-danger-soft px-3.5 py-3 text-sm text-danger-deep"
        >
          ⚠️ {toApiError(change.error).message}
        </div>
      ) : null}
      <GoalPicker type={goal.type} target={goal.target} onChange={setGoal} />
      <div className="flex gap-2.5 rounded-[14px] bg-warn-soft px-3.5 py-3 text-[13px] leading-normal text-warn-ink">
        <span aria-hidden="true">💡</span>
        <span>
          เป้าใหม่มีผลตั้งแต่รอบถัดไป รอบปัจจุบันยังนับแบบเดิม ถ้าเปลี่ยนประเภทเป้า Streak จะเริ่มนับใหม่ เพื่อนใน Club
          จะเห็นการเปลี่ยนแปลงนี้ด้วย
        </span>
      </div>
      <Button
        className="self-end"
        disabled={unchanged || change.isPending}
        onClick={() => {
          change.mutate(
            { goalType: goal.type, goalTarget: goal.target },
            {
              onSuccess: (c) => {
                toast.show(c.pendingGoal ? "บันทึกเป้าใหม่แล้ว" : "ยกเลิกเป้าที่รอมีผลแล้ว");
              },
            },
          );
        }}
      >
        {change.isPending ? "กำลังบันทึก…" : "บันทึกเป้า"}
      </Button>
    </section>
  );
}
