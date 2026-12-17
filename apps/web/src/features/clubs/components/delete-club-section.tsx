import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { useToast } from "@/components/toast";
import { trimText } from "@/lib/text";
import { toApiError } from "@/service/api-error";
import type { Club } from "../api/clubs-api";
import { useDeleteClub } from "../api/use-clubs";

export interface DeleteClubSectionProps {
  club: Pick<Club, "id" | "name">;
}

/**
 * Owner deletes the club for good (US-5.3, Look D club-settings.dc.html). The
 * button works only once the typed name matches after trimming both ends
 * ([C #39]); the server checks it again. Afterwards the owner lands on Home.
 */
export function DeleteClubSection({ club }: DeleteClubSectionProps) {
  const remove = useDeleteClub(club.id);
  const navigate = useNavigate();
  const toast = useToast();
  const [typed, setTyped] = useState("");
  const matches = trimText(typed) === club.name;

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
          className="bg-card aria-disabled:cursor-not-allowed aria-disabled:opacity-50"
          value={typed}
          // readOnly, not disabled, while sending: Enter-submit keeps focus here.
          readOnly={remove.isPending}
          aria-disabled={remove.isPending || undefined}
          onChange={(e) => {
            setTyped(e.target.value);
          }}
        />
        {remove.isError ? (
          <p role="alert" className="m-0 text-sm text-danger-ink">
            ⚠️ {toApiError(remove.error).message}
          </p>
        ) : null}
        {/* While sending the button stays focusable (aria-disabled): a disabled
            button would drop focus to the page. */}
        <Button
          type="submit"
          intent="danger"
          className="self-start aria-disabled:cursor-not-allowed aria-disabled:opacity-50"
          disabled={!matches && !remove.isPending}
          aria-disabled={remove.isPending || undefined}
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
