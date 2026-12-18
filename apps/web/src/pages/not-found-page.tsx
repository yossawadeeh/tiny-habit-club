import { Link } from "react-router-dom";
import { buttonVariants } from "@/components/button";

/** Any address that is not a screen of the app (PRD 6.2 error states). */
export function NotFoundPage() {
  return (
    <section className="mx-auto flex max-w-[480px] flex-col items-start gap-3 rounded-card bg-card p-6">
      <span aria-hidden="true" className="text-5xl">
        🧭
      </span>
      <h1 className="m-0 text-2xl font-extrabold">ไม่พบหน้านี้</h1>
      <p className="m-0 text-muted">ลิงก์อาจพิมพ์ผิดหรือหน้านี้ถูกย้ายแล้ว</p>
      <Link to="/home" className={buttonVariants({ intent: "secondary" })}>
        กลับหน้าแรก
      </Link>
    </section>
  );
}
