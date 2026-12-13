import { useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { useToast } from "@/components/toast";
import { toApiError } from "@/service/api-error";
import type { Club } from "../api/clubs-api";
import { useDeleteClub } from "../api/use-clubs";

export interface DeleteClubSectionProps {
  club: Pick<Club, "id" | "name">;
}

/**
 * Owner deletes the club for good (US-5.3, Look D DailyClubSettings). The
 * button works only once the typed name matches after trimming both ends
 * ([C #39]); the server checks it again. Afterwards the owner lands on Home.
 */
export function DeleteClubSection({ club }: DeleteClubSectionProps) {
  const remove = useDeleteClub(club.id);
  const navigate = useNavigate();
  const toast = useToast();
  const [typed, setTyped] = useState("");
  const buttonRef = useRef<HTMLButtonElement>(null);
  const matches = typed.trim() === club.name;

  return (
    <section
      aria-labelledby="club-delete-title"
      className="flex flex-col gap-3.5 rounded-card bg-danger-soft p-6"
    >
      <h2 id="club-delete-title" className="m-0 text-lg font-extrabold text-danger-deep">
        🗑️ ลบ Club
      </h2>
      <p className="m-0 text-sm leading-relaxed">
        ข้อมูลทั้งหมดจะถูกลบถาวร ทั้ง Check-in, รูป, Reaction และ Chat สมาชิกที่เปิดอยู่จะถูกพากลับหน้าแรกทันที
      </p>
      <form
        noValidate
        className="flex flex-col gap-3.5"
        onSubmit={(e) => {
          e.preventDefault();
          if (!matches || remove.isPending) return;
          remove.mutate(typed, {
            onSuccess: () => {
              toast.show("ลบ Club แล้ว");
              void navigate("/home", { replace: true });
            },
            // The button was disabled while sending: give focus back to it.
            onError: () => buttonRef.current?.focus(),
          });
        }}
      >
        <TextField
          label="พิมพ์ชื่อ Club เพื่อยืนยัน"
          placeholder={club.name}
          // The name must match exactly: no keyboard capitalising or correcting it.
          autoComplete="off"
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          className="bg-card"
          value={typed}
          disabled={remove.isPending}
          onChange={(e) => {
            setTyped(e.target.value);
          }}
        />
        {remove.isError ? (
          <p role="alert" className="m-0 text-sm text-danger-ink">
            ⚠️ {toApiError(remove.error).message}
          </p>
        ) : null}
        <Button
          ref={buttonRef}
          type="submit"
          intent="danger"
          className="self-start"
          disabled={!matches || remove.isPending}
        >
          {remove.isPending ? "กำลังลบ…" : "ลบ Club ถาวร"}
        </Button>
      </form>
      <p className="m-0 flex gap-2 text-[13px] leading-normal text-muted">
        <span aria-hidden="true">💡</span>
        <span>Owner ออกจาก Club ไม่ได้ ถ้าไม่อยากอยู่ต่อ ให้ลบ Club แทน</span>
      </p>
    </section>
  );
}
