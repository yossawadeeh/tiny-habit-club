// @vitest-environment jsdom
import { act, cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  mockIntersectionObserver,
  mockReducedMotion,
  renderWithProviders,
  type IntersectionObserverMock,
} from "@/test-utils";
import { makeApiError } from "@/service/api-error";
import { LoginPage } from "./login-page";
import { RegisterPage } from "./register-page";

const { getMock, postMock } = vi.hoisted(() => ({ getMock: vi.fn(), postMock: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get: getMock, post: postMock } }));

// Login and register animation (task 064, PRD 7.1 M13-M14, [C #64]).

const ANIMATED = '[class*="animate-"]';
const PAGES = [
  { name: "login", ui: <LoginPage />, heading: "เข้าสู่ระบบ" },
  { name: "register", ui: <RegisterPage />, heading: "สมัครสมาชิก ✨" },
] as const;

let io: IntersectionObserverMock | undefined;
let restoreMotion: (() => void) | undefined;

function setVisibility(state: "visible" | "hidden") {
  Object.defineProperty(document, "visibilityState", { value: state, configurable: true });
  document.dispatchEvent(new Event("visibilitychange"));
}

beforeEach(() => {
  getMock.mockRejectedValue(makeApiError(401, "UNAUTHENTICATED", "กรุณาเข้าสู่ระบบ"));
});
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
  io?.restore();
  io = undefined;
  restoreMotion?.();
  restoreMotion = undefined;
  setVisibility("visible");
});

function decorOf(container: HTMLElement): HTMLElement[] {
  return [...container.querySelectorAll<HTMLElement>("[data-decor]")];
}

describe.each(PAGES)("$name page animation", ({ ui, heading }) => {
  it("has turning and floating decorations, hidden from screen readers and never tapped", () => {
    const { container } = renderWithProviders(ui);
    const decor = decorOf(container);
    expect(decor.length).toBeGreaterThanOrEqual(4);
    expect(decor.some((el) => el.className.includes("animate-bloom"))).toBe(true);
    for (const el of decor) {
      expect(el.closest('[aria-hidden="true"]'), el.outerHTML).not.toBeNull();
      expect(el.className).toContain("pointer-events-none");
      expect(el.className).toMatch(/animate-/);
    }
  });

  it("keeps decorations out of the form and the links", () => {
    const { container } = renderWithProviders(ui);
    for (const el of decorOf(container)) {
      expect(el.closest("form, a, label, button"), el.outerHTML).toBeNull();
    }
    // Nothing inside the form moves: not the fields, labels, errors or the button.
    expect(container.querySelector(`form ${ANIMATED}`)).toBeNull();
  });

  it("brings the two panels in once, with the form card a little after the colour panel", () => {
    const { container } = renderWithProviders(ui);
    const entering = [...container.querySelectorAll<HTMLElement>(".animate-enter")];
    expect(entering).toHaveLength(2);
    const [first, second] = entering;
    expect(parseInt(first.style.animationDelay || "0", 10)).toBeLessThan(
      parseInt(second.style.animationDelay || "0", 10),
    );
    expect(second.querySelector("form")).not.toBeNull();
    expect(screen.getByRole("heading", { level: 1, name: heading })).toBeTruthy();
  });

  it("does not use an IntersectionObserver", () => {
    io = mockIntersectionObserver();
    renderWithProviders(ui);
    expect(io.created()).toBe(0);
  });

  it("adds no animation at all under reduced motion, and still shows the decorations", () => {
    restoreMotion = mockReducedMotion(true);
    io = mockIntersectionObserver();
    const { container } = renderWithProviders(ui);
    expect(container.querySelectorAll(ANIMATED)).toHaveLength(0);
    expect(container.querySelectorAll(".opacity-0")).toHaveLength(0);
    expect(decorOf(container).length).toBeGreaterThanOrEqual(4);
    expect(io.created()).toBe(0);
  });

  it("pauses the loops while the tab is hidden", () => {
    const { container } = renderWithProviders(ui);
    const root = container.firstElementChild;
    expect(root?.getAttribute("data-motion-paused")).toBeNull();
    act(() => {
      setVisibility("hidden");
    });
    expect(root?.getAttribute("data-motion-paused")).toBe("true");
    act(() => {
      setVisibility("visible");
    });
    expect(root?.getAttribute("data-motion-paused")).toBeNull();
  });
});

describe("login page", () => {
  it("shows a wrong-password error at once, with no animation on it", async () => {
    postMock.mockRejectedValue(
      makeApiError(401, "INVALID_CREDENTIALS", "Email หรือ Password ไม่ถูกต้อง"),
    );
    renderWithProviders(<LoginPage />);
    const user = userEvent.setup();
    await user.type(await screen.findByLabelText("Email"), "mind@x.com");
    await user.type(screen.getByLabelText("Password"), "wrong-pass-1");
    await user.click(screen.getByRole("button", { name: "เข้าสู่ระบบ" }));
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("Email หรือ Password ไม่ถูกต้อง");
    expect(alert.className).not.toMatch(/animate-|opacity-0/);
    expect(alert.closest('[class*="animate-"]')?.querySelector("form")).not.toBeNull();
  });

  it("keeps all its text, fields and links", () => {
    renderWithProviders(<LoginPage />);
    expect(screen.getByText("ยินดีต้อนรับกลับ 👋")).toBeTruthy();
    expect(screen.getByLabelText("Email")).toBeTruthy();
    expect(screen.getByRole("link", { name: "สมัครสมาชิก" }).getAttribute("href")).toBe("/register");
  });
});

describe("the two pages", () => {
  it("are related but not identical: the decorations sit differently", () => {
    const login = renderWithProviders(<LoginPage />);
    const loginDecor = decorOf(login.container).map((el) => `${el.textContent}|${el.className}`);
    cleanup();
    const register = renderWithProviders(<RegisterPage />);
    const registerDecor = decorOf(register.container).map(
      (el) => `${el.textContent}|${el.className}`,
    );
    expect(registerDecor).not.toEqual(loginDecor);
  });
});
