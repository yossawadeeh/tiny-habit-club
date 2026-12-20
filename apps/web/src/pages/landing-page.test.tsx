// @vitest-environment jsdom
import { act, cleanup, screen, waitFor, within } from "@testing-library/react";
import { useLocation, useNavigationType } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AppRoutes } from "@/app";
import { makeApiError } from "@/service/api-error";
import { renderWithProviders } from "@/test-utils";

const { getMock } = vi.hoisted(() => ({ getMock: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get: getMock, post: vi.fn() } }));

const me = { id: "u1", email: "mind@x.com", displayName: "มายด์", avatarUrl: null };

function signedOut() {
  getMock.mockRejectedValue(makeApiError(401, "UNAUTHENTICATED", "กรุณาเข้าสู่ระบบ"));
}

function signedIn() {
  getMock.mockImplementation((url: string) =>
    Promise.resolve({
      data: { apiVersion: "1.0.0", data: url === "/clubs" ? { items: [] } : { item: me } },
    }),
  );
}

async function renderLanding() {
  const result = renderWithProviders(<AppRoutes />, { path: "/" });
  await waitFor(() => {
    expect(result.client.getQueryState(["auth", "me"])?.fetchStatus).toBe("idle");
  });
  return result;
}

function NavigationProbe() {
  const location = useLocation();
  return <p>{`${useNavigationType()} ${location.pathname}`}</p>;
}

function hrefOf(name: string) {
  return screen.getByRole("link", { name }).getAttribute("href");
}

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

describe("landing page for a guest", () => {
  it("shows a single headline from the mockup", async () => {
    signedOut();
    await renderLanding();

    const headings = screen.getAllByRole("heading", { level: 1 });
    expect(headings).toHaveLength(1);
    expect(headings[0]?.textContent).toContain("มีคนเห็น");
    expect(headings[0]?.textContent).toContain("ก็ไม่อยาก");
    expect(headings[0]?.textContent).toContain("เลิก");
  });

  it("sends every sign-up button to /register and every sign-in button to /login", async () => {
    signedOut();
    await renderLanding();

    expect(hrefOf("สมัคร")).toBe("/register");
    expect(hrefOf("เริ่มสร้าง Club")).toBe("/register");
    expect(hrefOf("สร้าง Club แรก")).toBe("/register");
    expect(hrefOf("เข้าสู่ระบบ")).toBe("/login");
    expect(hrefOf("มีบัญชีแล้ว")).toBe("/login");
  });

  it("has header and main landmarks, with the sign-in links in the header", async () => {
    signedOut();
    await renderLanding();

    const header = screen.getByRole("banner");
    expect(within(header).getByRole("link", { name: "เข้าสู่ระบบ" })).toBeTruthy();
    expect(within(header).getByRole("link", { name: "สมัคร" })).toBeTruthy();
    expect(screen.getByRole("main")).toBeTruthy();
  });

  it("stays on the landing page once the session check says not signed in", async () => {
    signedOut();
    await renderLanding();

    expect(getMock).toHaveBeenCalledWith("/auth/me");
    expect(screen.getByRole("heading", { level: 1 })).toBeTruthy();
    expect(screen.queryByRole("navigation", { name: "เมนูหลัก" })).toBeNull();
  });

  it("shows the landing page while the session check is still running", () => {
    getMock.mockReturnValue(new Promise(() => undefined));
    renderWithProviders(<AppRoutes />, { path: "/" });

    expect(screen.getByRole("heading", { level: 1 }).textContent).toContain("มีคนเห็น");
    expect(screen.getByRole("link", { name: "เริ่มสร้าง Club" })).toBeTruthy();
  });

  it("still shows the landing page when the session check fails", async () => {
    getMock.mockRejectedValue(makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด"));
    await renderLanding();

    expect(screen.getByRole("heading", { level: 1 }).textContent).toContain("มีคนเห็น");
    expect(screen.queryByRole("alert")).toBeNull();
  });
});

describe("landing page for a signed-in user", () => {
  it("goes straight to /home, replacing / in the history", async () => {
    signedIn();
    renderWithProviders(
      <>
        <AppRoutes />
        <NavigationProbe />
      </>,
      { path: "/" },
    );

    expect(await screen.findByRole("navigation", { name: "เมนูหลัก" })).toBeTruthy();
    expect(screen.getByText("REPLACE /home")).toBeTruthy();
    expect(screen.queryByRole("link", { name: "เริ่มสร้าง Club" })).toBeNull();
  });
});

describe("landing page motion (task 060)", () => {
  it("pauses the page's animations while the tab is hidden, and resumes when it is shown", async () => {
    signedOut();
    const { container } = await renderLanding();
    const root = container.firstElementChild as HTMLElement;
    expect(root.getAttribute("data-motion-paused")).toBeNull();

    const set = (state: "visible" | "hidden") => {
      Object.defineProperty(document, "visibilityState", { value: state, configurable: true });
      document.dispatchEvent(new Event("visibilitychange"));
    };
    act(() => {
      set("hidden");
    });
    expect(root.getAttribute("data-motion-paused")).toBe("true");
    act(() => {
      set("visible");
    });
    expect(root.getAttribute("data-motion-paused")).toBeNull();
  });
});
