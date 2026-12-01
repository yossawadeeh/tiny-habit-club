import { ChangePasswordForm } from "@/features/auth";

export function ChangePasswordPage() {
  return (
    <>
      <h1 className="m-0 text-[28px] font-extrabold tracking-tight md:text-[38px]">
        🔑 เปลี่ยนรหัสผ่าน
      </h1>
      <ChangePasswordForm />
    </>
  );
}
