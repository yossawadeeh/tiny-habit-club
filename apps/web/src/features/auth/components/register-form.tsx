import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { toApiError } from "@/service/api-error";
import { useRegister } from "../api/use-session";
import { registerSchema, type RegisterForm as RegisterValues } from "../utils/auth-schemas";

export interface RegisterFormProps {
  onSuccess: () => void;
  submitLabel?: string;
}

export function RegisterForm({ onSuccess, submitLabel = "สมัครสมาชิก" }: RegisterFormProps) {
  const registerMutation = useRegister();
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterValues>({ resolver: zodResolver(registerSchema) });

  const apiError = registerMutation.error ? toApiError(registerMutation.error) : null;
  // "Email นี้ถูกใช้แล้ว" belongs under the email field (Look D register.dc.html).
  const emailError =
    errors.email?.message ?? (apiError?.code === "EMAIL_TAKEN" ? apiError.message : undefined);
  const generalError = apiError && apiError.code !== "EMAIL_TAKEN" ? apiError.message : null;

  return (
    <form
      noValidate
      className="flex flex-col gap-[18px]"
      onSubmit={(e) => {
        void handleSubmit((values) => {
          registerMutation.mutate(values, { onSuccess });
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
      <TextField
        label="ชื่อที่แสดง"
        autoComplete="nickname"
        hint="1–30 ตัวอักษร ใช้ Emoji ได้ ซ้ำกับคนอื่นได้"
        error={errors.displayName?.message}
        {...register("displayName")}
      />
      <TextField
        label="Email"
        type="email"
        autoComplete="email"
        error={emailError}
        {...register("email")}
      />
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <TextField
          label="Password"
          type="password"
          autoComplete="new-password"
          error={errors.password?.message}
          {...register("password")}
        />
        <TextField
          label="ยืนยัน Password"
          type="password"
          autoComplete="new-password"
          error={errors.passwordConfirm?.message}
          {...register("passwordConfirm")}
        />
      </div>
      <span className="-mt-2 text-[13px] text-muted">8–72 ตัวอักษร</span>
      <div className="flex gap-2.5 rounded-input bg-warn-soft px-3.5 py-3 text-[13px] leading-normal text-warn-ink">
        <span aria-hidden="true">🔑</span>
        <span>จดรหัสผ่านไว้ให้ดีนะ ตอนนี้ยังรีเซ็ตรหัสผ่านทาง Email ไม่ได้ ถ้าลืม ติดต่อผู้ดูแลระบบได้เลย</span>
      </div>
      <Button type="submit" size="lg" block disabled={registerMutation.isPending}>
        {registerMutation.isPending ? "กำลังสมัคร…" : submitLabel}
      </Button>
    </form>
  );
}
