import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Link, useNavigate } from "react-router-dom";
import { Button, buttonVariants } from "@/components/button";
import { TextField } from "@/components/text-field";
import { useToast } from "@/components/toast";
import { toApiError } from "@/service/api-error";
import { useChangePassword, useSession } from "../api/use-session";
import { changePasswordSchema, type ChangePasswordForm as Values } from "../utils/auth-schemas";

/**
 * Look D: docs/product/mockups/change-password.dc.html (US-1.3). With an
 * admin's temporary password (US-12.1 AC4) the same form asks for that
 * password, can't be skipped, and goes Home afterwards.
 */
export function ChangePasswordForm() {
  const mutation = useChangePassword();
  const toast = useToast();
  const navigate = useNavigate();
  const temporary = useSession().data?.mustChangePassword === true;
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<Values>({ resolver: zodResolver(changePasswordSchema) });

  const apiError = mutation.error ? toApiError(mutation.error) : null;
  const currentError =
    errors.currentPassword?.message ??
    (apiError?.code === "CURRENT_PASSWORD_WRONG" ? apiError.message : undefined);
  const generalError =
    apiError && apiError.code !== "CURRENT_PASSWORD_WRONG" ? apiError.message : null;

  return (
    <form
      noValidate
      className="flex max-w-[560px] flex-col gap-[18px] rounded-card border-[1.5px] border-dashed border-line bg-card p-7"
      onSubmit={(e) => {
        void handleSubmit((values) => {
          mutation.mutate(values, {
            onSuccess: () => {
              reset();
              toast.show(temporary ? "ตั้งรหัสผ่านใหม่แล้ว" : "เปลี่ยนรหัสผ่านแล้ว");
              if (temporary) void navigate("/home", { replace: true });
            },
          });
        })(e);
      }}
    >
      {generalError ? (
        <div
          role="alert"
          className="rounded-input bg-danger-soft px-3.5 py-3 text-sm text-danger-deep"
        >
          ⚠️ {generalError}
        </div>
      ) : null}
      {temporary ? (
        <p role="note" className="m-0 rounded-input bg-warn-soft px-3.5 py-3 text-sm text-warn-ink">
          ผู้ดูแลตั้งรหัสผ่านชั่วคราวให้คุณ กรุณาตั้งรหัสผ่านใหม่ก่อนใช้งานต่อ
        </p>
      ) : null}
      <TextField
        label={temporary ? "รหัสผ่านชั่วคราว" : "รหัสผ่านปัจจุบัน"}
        type="password"
        autoComplete="current-password"
        error={currentError}
        {...register("currentPassword")}
      />
      <TextField
        label="รหัสผ่านใหม่"
        type="password"
        autoComplete="new-password"
        hint="8–72 ตัวอักษร"
        error={errors.newPassword?.message}
        {...register("newPassword")}
      />
      <TextField
        label="พิมพ์รหัสผ่านใหม่อีกครั้ง"
        type="password"
        autoComplete="new-password"
        error={errors.newPasswordConfirm?.message}
        {...register("newPasswordConfirm")}
      />
      {temporary ? null : (
        <div className="flex gap-2.5 rounded-[14px] bg-warn-soft px-3.5 py-3 text-[13px] leading-normal text-warn-ink">
          <span aria-hidden="true">📱</span>
          <span>เปลี่ยนแล้ว อุปกรณ์อื่นที่ล็อกอินอยู่จะถูกออกจากระบบ ส่วนเครื่องนี้ยังใช้งานต่อได้</span>
        </div>
      )}
      <div className="flex flex-wrap justify-end gap-2.5">
        {temporary ? null : (
          <Link to="/account/profile" className={buttonVariants({ intent: "secondary" })}>
            ยกเลิก
          </Link>
        )}
        <Button type="submit" disabled={mutation.isPending}>
          {mutation.isPending ? "กำลังบันทึก…" : temporary ? "ตั้งรหัสผ่านใหม่" : "เปลี่ยนรหัสผ่าน"}
        </Button>
      </div>
    </form>
  );
}
