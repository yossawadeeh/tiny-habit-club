import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Button } from "@/components/button";
import { TextField } from "@/components/text-field";
import { toApiError } from "@/service/api-error";
import type { CurrentUser } from "../api/auth-api";
import { useLogin } from "../api/use-session";
import { loginSchema, type LoginForm as LoginValues } from "../utils/auth-schemas";

export interface LoginFormProps {
  onSuccess: (user: CurrentUser) => void;
}

export function LoginForm({ onSuccess }: LoginFormProps) {
  const loginMutation = useLogin();
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginValues>({ resolver: zodResolver(loginSchema) });

  const apiError = loginMutation.error ? toApiError(loginMutation.error) : null;

  return (
    <form
      noValidate
      className="flex flex-col gap-[18px]"
      onSubmit={(e) => {
        void handleSubmit((values) => {
          loginMutation.mutate(values, { onSuccess });
        })(e);
      }}
    >
      {apiError ? (
        <div
          role="alert"
          className="flex gap-2.5 rounded-input bg-danger-soft px-3.5 py-3 text-sm text-danger-deep"
        >
          <span aria-hidden="true">{apiError.code === "LOGIN_LOCKED" ? "⏳" : "⚠️"}</span>
          <span>{apiError.message}</span>
        </div>
      ) : null}
      <TextField
        label="Email"
        type="email"
        autoComplete="email"
        error={errors.email?.message}
        {...register("email")}
      />
      <TextField
        label="Password"
        type="password"
        autoComplete="current-password"
        error={errors.password?.message}
        {...register("password")}
      />
      <span className="text-[13px] text-muted">🔑 ลืมรหัสผ่าน? ติดต่อผู้ดูแลระบบเพื่อขอรหัสผ่านชั่วคราว</span>
      <Button type="submit" size="lg" block disabled={loginMutation.isPending}>
        {loginMutation.isPending ? "กำลังเข้าสู่ระบบ…" : "เข้าสู่ระบบ"}
      </Button>
    </form>
  );
}
