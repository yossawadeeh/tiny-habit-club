import { BrowserRouter, Outlet, Route, Routes } from "react-router-dom";
import { AppLayout } from "@/components/app-layout";
import { PagePlaceholder } from "@/components/page-placeholder";
import { ToastProvider } from "@/components/toast";
import { AccountMenu, RequireAuth } from "@/features/auth";
import { AccountPage } from "@/pages/account-page";
import { ChangePasswordPage } from "@/pages/change-password-page";
import { LoginPage } from "@/pages/login-page";
import { RegisterPage } from "@/pages/register-page";

/**
 * Multi-page app on plain Vite → react-router (routing-decision.md case 3).
 * Every screen from PRD Section 6 has a route; screens are filled in by later issues.
 */
export function App() {
  return (
    <ToastProvider>
      <BrowserRouter>
        <AppRoutes />
      </BrowserRouter>
    </ToastProvider>
  );
}

export function AppRoutes() {
  return (
    <Routes>
      {/* public */}
      <Route path="/" element={<PublicShell />}>
        <Route
          index
          element={<PagePlaceholder title="Tiny Habit Club" issue="Landing (สัปดาห์ 5–6)" />}
        />
        <Route path="login" element={<LoginPage />} />
        <Route path="register" element={<RegisterPage />} />
        <Route path="join/:token" element={<PagePlaceholder title="เข้าร่วม Club" issue="010" />} />
      </Route>

      {/* signed in — RequireAuth sends guests to /login?next=… (US-1.2 AC5) */}
      <Route element={<SignedInShell />}>
        <Route path="home" element={<PagePlaceholder title="หน้าแรก" issue="008" />} />
        <Route path="clubs/new" element={<PagePlaceholder title="สร้าง Club" issue="008" />} />
        <Route
          path="clubs/:clubId"
          element={<PagePlaceholder title="หน้า Club" issue="สัปดาห์ 2" />}
        />
        <Route
          path="clubs/:clubId/settings"
          element={<PagePlaceholder title="ตั้งค่า Club" issue="009" />}
        />
        <Route path="account" element={<AccountPage />} />
        <Route
          path="account/profile"
          element={<PagePlaceholder title="โปรไฟล์ของฉัน" issue="007" />}
        />
        <Route path="account/password" element={<ChangePasswordPage />} />
      </Route>

      <Route path="*" element={<PagePlaceholder title="ไม่พบหน้านี้" issue="—" />} />
    </Routes>
  );
}

function PublicShell() {
  return (
    <div className="min-h-dvh bg-canvas px-4 py-6 md:px-6 md:py-9">
      <div className="mx-auto max-w-[1100px]">
        <Outlet />
      </div>
    </div>
  );
}

function SignedInShell() {
  return (
    <RequireAuth>
      <AppLayout accountSlot={<AccountMenu />}>
        <Outlet />
      </AppLayout>
    </RequireAuth>
  );
}
