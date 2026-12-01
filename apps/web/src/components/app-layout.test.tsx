// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it } from "vitest";
import { AppRoutes } from "@/app";

afterEach(cleanup);

function renderAt(path: string) {
  render(
    <MemoryRouter initialEntries={[path]}>
      <AppRoutes />
    </MemoryRouter>,
  );
}

describe("signed-in layout", () => {
  it("has the desktop sidebar and the 3-button mobile bar", () => {
    renderAt("/home");
    expect(screen.getByRole("navigation", { name: "เมนูหลัก" })).toBeTruthy();
    const bottom = screen.getByRole("navigation", { name: "เมนูล่าง" });
    expect(bottom.querySelectorAll("a")).toHaveLength(3);
    expect(bottom.textContent).toContain("หน้าแรก");
    expect(bottom.textContent).toContain("สร้าง Club");
    expect(bottom.textContent).toContain("บัญชี");
  });

  it("marks the current page in the sidebar", () => {
    renderAt("/home");
    const sidebar = screen.getByRole("navigation", { name: "เมนูหลัก" });
    const current = sidebar.querySelector('[aria-current="page"]');
    expect(current?.textContent).toContain("หน้าแรก");
  });
});

describe("public pages", () => {
  it("renders login without the app navigation", () => {
    renderAt("/login");
    expect(screen.getByRole("heading", { name: "เข้าสู่ระบบ" })).toBeTruthy();
    expect(screen.queryByRole("navigation", { name: "เมนูหลัก" })).toBeNull();
  });
});
