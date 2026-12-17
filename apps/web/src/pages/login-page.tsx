import { Link, Navigate, useNavigate, useSearchParams } from "react-router-dom";
import { LoginForm, signedInPath, useSession } from "@/features/auth";
import { safeNextPath } from "@/service/api-error";

/** Look D: docs/product/mockups/login.dc.html */
export function LoginPage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const session = useSession();
  const next = safeNextPath(params.get("next"));

  if (session.data) return <Navigate to={signedInPath(session.data, next)} replace />;

  return (
    <div className="flex flex-wrap gap-3.5 rounded-frame bg-surface p-3.5 shadow-frame">
      <section className="relative flex min-h-[260px] flex-[1_1_380px] flex-col gap-4 overflow-hidden rounded-panel bg-ink-strong p-8 text-white md:min-h-[560px]">
        <div className="flex items-center gap-2.5">
          <span
            aria-hidden="true"
            className="flex size-[38px] items-center justify-center rounded-xl bg-sun text-xl"
          >
            🌱
          </span>
          <span className="text-lg font-extrabold">Tiny Habit Club</span>
        </div>
        <h2 className="m-0 mt-10 text-[42px] leading-tight font-extrabold tracking-tight">
          ยินดีต้อนรับกลับ 👋
        </h2>
        <p className="m-0 max-w-[320px] text-base leading-relaxed text-on-dark-muted">
          เพื่อนใน Club รอดูคุณ Check-in วันนี้อยู่
        </p>
        <span
          aria-hidden="true"
          className="absolute -right-1.5 -bottom-6 text-[180px] leading-none"
        >
          🌻
        </span>
      </section>

      <section className="flex flex-[1_1_420px] flex-col justify-center gap-[18px] rounded-panel bg-card px-6 py-10 md:px-9">
        <h1 className="m-0 text-[32px] font-extrabold tracking-tight">เข้าสู่ระบบ</h1>
        <LoginForm
          onSuccess={(user) => {
            void navigate(signedInPath(user, next), { replace: true });
          }}
        />
        <span className="text-center text-sm text-muted">
          ยังไม่มีบัญชี?{" "}
          <Link to={`/register${params.size ? `?${params.toString()}` : ""}`} className="font-bold">
            สมัครสมาชิก
          </Link>
        </span>
      </section>
    </div>
  );
}
