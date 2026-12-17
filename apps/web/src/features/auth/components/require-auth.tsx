import { type ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { Skeleton } from "@/components/skeleton";
import { Button } from "@/components/button";
import { useSession } from "../api/use-session";

export interface RequireAuthProps {
  children: ReactNode;
}

/** Where a user with an admin's temporary password must go first (US-12.1 AC4). */
export const SET_NEW_PASSWORD_PATH = "/account/password";

/**
 * Guards signed-in pages (US-1.2 AC5): not signed in → /login?next=<this page>,
 * and the login page sends the user back here afterwards. A user with a
 * temporary password goes to set a new one first (US-12.1 AC4).
 */
export function RequireAuth({ children }: RequireAuthProps) {
  const session = useSession();
  const location = useLocation();

  if (session.isPending) {
    return (
      <div aria-busy="true" aria-label="กำลังโหลด" className="flex flex-col gap-4 p-6">
        <Skeleton className="h-10 w-1/3" />
        <Skeleton className="h-40 w-full" />
      </div>
    );
  }
  if (session.isError) {
    return (
      <div role="alert" className="m-6 flex flex-col items-start gap-3 rounded-card bg-card p-6">
        <p className="m-0">โหลดข้อมูลบัญชีไม่สำเร็จ</p>
        <Button
          intent="secondary"
          onClick={() => {
            void session.refetch();
          }}
        >
          ลองใหม่
        </Button>
      </div>
    );
  }
  if (!session.data) {
    const next = encodeURIComponent(location.pathname + location.search);
    return <Navigate to={`/login?next=${next}`} replace />;
  }
  if (session.data.mustChangePassword && location.pathname !== SET_NEW_PASSWORD_PATH) {
    return <Navigate to={SET_NEW_PASSWORD_PATH} replace />;
  }
  return <>{children}</>;
}
