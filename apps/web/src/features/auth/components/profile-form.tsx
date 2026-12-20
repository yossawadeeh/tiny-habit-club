import { zodResolver } from "@hookform/resolvers/zod";
import { useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { Avatar } from "@/components/avatar";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { IMAGE_MAX_MB } from "@/lib/image-upload";
import { useToast } from "@/components/toast";
import { toApiError } from "@/service/api-error";
import type { CurrentUser } from "../api/auth-api";
import { useRemoveAvatar, useUpdateProfile, useUploadAvatar } from "../api/use-session";
import {
  profileSchema,
  validateAvatarFile,
  type ProfileForm as Values,
} from "../utils/auth-schemas";

export interface ProfileFormProps {
  user: CurrentUser;
}

/** Look D: docs/product/mockups/profile.dc.html (F2). */
export function ProfileForm({ user }: ProfileFormProps) {
  const toast = useToast();
  const fileRef = useRef<HTMLInputElement>(null);
  const [fileError, setFileError] = useState<string | null>(null);
  const update = useUpdateProfile();
  const upload = useUploadAvatar();
  const remove = useRemoveAvatar();
  const {
    register,
    handleSubmit,
    formState: { errors, isDirty },
    reset,
  } = useForm<Values>({
    resolver: zodResolver(profileSchema),
    defaultValues: { displayName: user.displayName },
  });

  const nameError =
    errors.displayName?.message ?? (update.error ? toApiError(update.error).message : undefined);
  const avatarBusy = upload.isPending || remove.isPending;

  return (
    <section className="flex flex-col gap-5 rounded-card border-[1.5px] border-dashed border-line bg-card p-7">
      <div className="flex flex-wrap items-center gap-4">
        <Avatar name={user.displayName} src={user.avatarUrl} size="lg" />
        <div className="flex flex-col gap-2">
          <span className="text-sm font-bold">รูปโปรไฟล์</span>
          <div className="flex flex-wrap gap-2">
            <Button
              size="sm"
              disabled={avatarBusy}
              onClick={() => {
                fileRef.current?.click();
              }}
            >
              {upload.isPending ? "กำลังอัปโหลด…" : "📷 อัปโหลดรูป"}
            </Button>
            {user.avatarUrl ? (
              <Button
                size="sm"
                intent="secondary"
                disabled={avatarBusy}
                onClick={() => {
                  remove.mutate(undefined, {
                    onSuccess: () => {
                      toast.show("ลบรูปแล้ว");
                    },
                    onError: (err) => {
                      toast.show(toApiError(err).message, "error");
                    },
                  });
                }}
              >
                ลบรูป
              </Button>
            ) : null}
          </div>
          <input
            ref={fileRef}
            type="file"
            accept="image/jpeg,image/png,image/webp"
            className="sr-only"
            aria-label="เลือกรูปโปรไฟล์"
            onChange={(e) => {
              const file = e.target.files?.[0];
              e.target.value = "";
              if (!file) return;
              const problem = validateAvatarFile(file);
              setFileError(problem);
              if (problem) return;
              upload.mutate(file, {
                onSuccess: () => {
                  toast.show("อัปโหลดรูปแล้ว");
                },
                onError: (err) => {
                  setFileError(toApiError(err).message);
                },
              });
            }}
          />
          {fileError ? (
            <span role="alert" className="text-note text-danger-ink">
              ⚠️ {fileError}
            </span>
          ) : (
            <span className="text-note text-muted">JPG, PNG, WebP ไม่เกิน {IMAGE_MAX_MB} MB</span>
          )}
        </div>
      </div>

      <form
        noValidate
        className="flex flex-col gap-5"
        onSubmit={(e) => {
          void handleSubmit((values) => {
            update.mutate(values, {
              onSuccess: (u) => {
                reset({ displayName: u.displayName });
                toast.show("บันทึกแล้ว");
              },
            });
          })(e);
        }}
      >
        <TextField
          label="ชื่อที่แสดง"
          hint="เพื่อนใน Club จะเห็นชื่อนี้ ทั้งในรายชื่อสมาชิกและใน Chat"
          error={nameError}
          {...register("displayName")}
        />
        <TextField label="Email" value={user.email} readOnly hint="🔒 ใช้เข้าสู่ระบบ เปลี่ยนไม่ได้" />
        <Button type="submit" className="self-end" disabled={!isDirty || update.isPending}>
          {update.isPending ? "กำลังบันทึก…" : "บันทึก"}
        </Button>
      </form>
    </section>
  );
}
