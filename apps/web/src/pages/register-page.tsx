import { Link, Navigate, useNavigate, useSearchParams } from "react-router-dom";
import { RegisterForm, useSession } from "@/features/auth";
import { safeNextPath } from "@/service/api-error";

/** Look D: docs/design/look-d/DailyRegister.dc.html (invite panel added in issue 010). */
export function RegisterPage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const session = useSession();
  const next = safeNextPath(params.get("next"));

  if (session.data) return <Navigate to={next} replace />;

  return (
    <div className="flex flex-wrap gap-3.5 rounded-frame bg-surface p-3.5 shadow-frame">
      <section className="relative flex min-h-[220px] flex-[1_1_380px] flex-col gap-[18px] overflow-hidden rounded-panel bg-sun p-8 md:min-h-[620px]">
        <div className="flex items-center gap-2.5">
          <span
            aria-hidden="true"
            className="flex size-[38px] items-center justify-center rounded-xl bg-card text-xl"
          >
            🌱
          </span>
          <span className="text-lg font-extrabold">Tiny Habit Club</span>
        </div>
        <h2 className="m-0 mt-8 text-[40px] leading-tight font-extrabold tracking-tight">
          ทำ Habit ไปด้วยกัน 👫
        </h2>
        <p className="m-0 max-w-[320px] text-[15px] leading-relaxed text-warn-ink">
          สร้าง Club ชวนเพื่อนด้วยลิงก์เดียว แล้ว Check-in ให้กันเห็นทุกวัน
        </p>
        <span
          aria-hidden="true"
          className="absolute -right-2.5 -bottom-8 text-[200px] leading-none"
        >
          👟
        </span>
      </section>

      <section className="flex flex-[1_1_420px] flex-col gap-[18px] rounded-panel bg-card px-6 py-9 md:px-9">
        <h1 className="m-0 text-[32px] font-extrabold tracking-tight">สมัครสมาชิก ✨</h1>
        <RegisterForm
          onSuccess={() => {
            void navigate(next, { replace: true });
          }}
        />
        <span className="text-center text-sm text-muted">
          มีบัญชีแล้ว?{" "}
          <Link to={`/login${params.size ? `?${params.toString()}` : ""}`} className="font-bold">
            เข้าสู่ระบบ
          </Link>
        </span>
      </section>
    </div>
  );
}
