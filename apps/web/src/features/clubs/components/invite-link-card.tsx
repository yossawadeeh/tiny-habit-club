import { useState } from "react";
import { Button } from "@/components/button";
import { useToast } from "@/components/toast";
import { toApiError } from "@/service/api-error";
import type { Club } from "../api/clubs-api";
import { useResetInvite } from "../api/use-clubs";
import { inviteUrl } from "../utils/invite";

export interface InviteLinkCardProps {
  club: Club;
}

/** Copy (any member, US-4.1) and reset (owner, US-4.2) the club's invite link. */
export function InviteLinkCard({ club }: InviteLinkCardProps) {
  const toast = useToast();
  const reset = useResetInvite(club.id);
  const [confirming, setConfirming] = useState(false);
  const url = inviteUrl(club.inviteToken);

  return (
    <section
      aria-labelledby="invite-title"
      className="flex flex-col gap-3 rounded-card border-[1.5px] border-dashed border-line bg-card p-6"
    >
      <h2 id="invite-title" className="m-0 text-lg font-extrabold">
        🔗 Invite Link
      </h2>
      <div className="flex flex-wrap gap-2">
        <input
          readOnly
          aria-label="Invite Link"
          value={url}
          className="min-h-12 min-w-0 flex-1 rounded-input bg-subtle px-4 text-sm text-ink-strong"
          onFocus={(e) => {
            e.target.select();
          }}
        />
        <Button
          onClick={() => {
            navigator.clipboard.writeText(url).then(
              () => {
                toast.show("คัดลอกลิงก์แล้ว");
              },
              () => {
                toast.show("คัดลอกไม่สำเร็จ ลองกดค้างที่ลิงก์แล้วคัดลอกเอง", "error");
              },
            );
          }}
        >
          คัดลอก
        </Button>
      </div>
      <span className="text-[13px] text-muted">👥 สมาชิกทุกคนคัดลอกได้ · ใครมีลิงก์ก็เข้าได้ทันที</span>

      {club.role === "owner" ? (
        <div className="flex flex-wrap items-center justify-between gap-2 border-t-[1.5px] border-dashed border-line pt-3">
          <span className="text-[13px] text-muted">ลิงก์หลุดไปที่อื่น? รีเซ็ตแล้วลิงก์เดิมใช้ไม่ได้ทันที</span>
          {confirming ? (
            <div role="group" aria-label="ยืนยันรีเซ็ตลิงก์" className="flex gap-2">
              <Button
                size="sm"
                intent="secondary"
                onClick={() => {
                  setConfirming(false);
                }}
              >
                ยกเลิก
              </Button>
              <Button
                size="sm"
                intent="danger"
                disabled={reset.isPending}
                onClick={() => {
                  reset.mutate(undefined, {
                    onSuccess: () => {
                      setConfirming(false);
                      toast.show("รีเซ็ตลิงก์แล้ว ลิงก์เดิมใช้ไม่ได้แล้ว");
                    },
                    onError: (err) => {
                      toast.show(toApiError(err).message, "error");
                    },
                  });
                }}
              >
                ยืนยันรีเซ็ต
              </Button>
            </div>
          ) : (
            <Button
              size="sm"
              intent="secondary"
              onClick={() => {
                setConfirming(true);
              }}
            >
              🔄 รีเซ็ตลิงก์
            </Button>
          )}
        </div>
      ) : null}
    </section>
  );
}
