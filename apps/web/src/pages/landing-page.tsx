import { Navigate } from "react-router-dom";
import { useSession } from "@/features/auth";
import {
  LandingFeatures,
  LandingFinalCta,
  LandingHeader,
  LandingHero,
  LandingSteps,
} from "@/features/landing";
import { usePageVisible } from "@/hooks/use-page-visible";

/**
 * Public landing at `/` (PRD Q3, [C #23]). Look D: docs/product/mockups/landing.dc.html
 *
 * Signed-in visitors go straight to /home. While the session check runs, or if it fails,
 * the page shows as for a guest (same as Login/Register) — guests never wait on it.
 * UI states: static content, so Loading/Empty/Error/Success are N/A.
 * Motion (task 060, PRD 7.1 M8-M12, [C #59]): flowers, floating cards, reveals; a hidden tab
 * pauses the loops (data-motion-paused, main.css) and reduced motion removes them in the components.
 */
export function LandingPage() {
  const session = useSession();
  const visible = usePageVisible();
  if (session.data) return <Navigate to="/home" replace />;

  return (
    <div
      data-motion-paused={visible ? undefined : "true"}
      className="min-h-dvh bg-canvas px-4 py-6 md:px-6 md:py-9"
    >
      <div className="mx-auto flex max-w-[1360px] flex-col gap-[22px] rounded-[32px] bg-surface p-3.5 shadow-frame md:p-[22px]">
        <LandingHeader />
        <main className="flex flex-col gap-[22px]">
          <LandingHero />
          <LandingFeatures />
          <LandingSteps />
          <LandingFinalCta />
        </main>
      </div>
    </div>
  );
}
