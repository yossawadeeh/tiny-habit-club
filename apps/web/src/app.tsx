import { BrowserRouter, Outlet, Route, Routes } from "react-router-dom";
import { AppLayout } from "@/components/app-layout";
import { ToastProvider } from "@/components/toast";
import { AccountMenu, AccountSheet, RequireAuth, useSession } from "@/features/auth";
import { ClubNav } from "@/features/clubs";
import { AccountPage } from "@/pages/account-page";
import { CreateClubPage } from "@/pages/create-club-page";
import { ClubPage } from "@/pages/club-page";
import { ClubSettingsPage } from "@/pages/club-settings-page";
import { HomePage } from "@/pages/home-page";
import { JoinByLinkPage } from "@/pages/join-by-link-page";
import { JoinPage } from "@/pages/join-page";
import { LandingPage } from "@/pages/landing-page";
import { ChangePasswordPage } from "@/pages/change-password-page";
import { ProfilePage } from "@/pages/profile-page";
import { LoginPage } from "@/pages/login-page";
import { NotFoundPage } from "@/pages/not-found-page";
import { RegisterPage } from "@/pages/register-page";

/**
 * Multi-page app on plain Vite → react-router (routing-decision.md case 3).
 * Every screen from PRD Section 6 has a route; screens are filled in by later tasks.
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
      {/* public — Landing has its own full-width frame (Look D), the rest share PublicShell */}
      <Route path="/" element={<LandingPage />} />
      <Route element={<PublicShell />}>
        <Route path="login" element={<LoginPage />} />
        <Route path="register" element={<RegisterPage />} />
        <Route path="join/:token" element={<JoinPage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>

      {/* signed in — RequireAuth sends guests to /login?next=… (US-1.2 AC5) */}
      <Route element={<SignedInShell />}>
        <Route path="home" element={<HomePage />} />
        <Route path="clubs/new" element={<CreateClubPage />} />
        <Route path="clubs/:clubId" element={<ClubPage />} />
        <Route path="clubs/:clubId/settings" element={<ClubSettingsPage />} />
        <Route path="account" element={<AccountPage />} />
        <Route path="account/profile" element={<ProfilePage />} />
        <Route path="account/password" element={<ChangePasswordPage />} />
        <Route path="account/join" element={<JoinByLinkPage />} />
      </Route>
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
  // No club list while a temporary password is in use: the API refuses it
  // until the new password is set (US-12.1 AC4).
  const mustChangePassword = useSession().data?.mustChangePassword === true;
  return (
    <RequireAuth>
      <AppLayout
        accountSlot={<AccountMenu />}
        accountSheet={(close) => <AccountSheet onClose={close} />}
        clubNav={mustChangePassword ? undefined : <ClubNav />}
      >
        <Outlet />
      </AppLayout>
    </RequireAuth>
  );
}
