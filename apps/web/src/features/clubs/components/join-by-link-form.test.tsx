// @vitest-environment jsdom
import { cleanup, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router-dom";
import { afterEach, describe, expect, it } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { JoinByLinkForm } from "./join-by-link-form";

const TOKEN = "Xk3p9QwLm2Zt7RvB5nYhJa";

afterEach(cleanup);

function renderForm() {
  return renderWithProviders(
    <Routes>
      <Route path="/account/join" element={<JoinByLinkForm />} />
      <Route path="/join/:token" element={<p>join page for the link</p>} />
    </Routes>,
    { path: "/account/join" },
  );
}

describe("join by link form (US-4.3 AC9)", () => {
  it("has a labelled link field with an example, a helper line and one button", () => {
    renderForm();
    const field = screen.getByLabelText<HTMLInputElement>("ลิงก์เชิญ");
    expect(field.placeholder).toContain("/join/");
    expect(screen.getByText("วางลิงก์ที่เพื่อนส่งให้ แล้วกดเข้าร่วม")).toBeTruthy();
    expect(screen.getByRole("button", { name: "ดูก่อนเข้าร่วม" })).toBeTruthy();
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("fills the width of the page instead of stopping at a narrow box (like task 061)", () => {
    const { container } = renderForm();
    expect(container.querySelector("form")?.className).not.toMatch(/max-w-/);
  });

  it("goes to the join page of a pasted link, whatever its host", async () => {
    const user = userEvent.setup();
    renderForm();
    await user.type(screen.getByLabelText("ลิงก์เชิญ"), `https://other.example/join/${TOKEN}?auto=1`);
    await user.click(screen.getByRole("button", { name: "ดูก่อนเข้าร่วม" }));
    expect(await screen.findByText("join page for the link")).toBeTruthy();
  });

  it("Enter in the field submits", async () => {
    const user = userEvent.setup();
    renderForm();
    await user.type(screen.getByLabelText("ลิงก์เชิญ"), `${TOKEN}{Enter}`);
    expect(await screen.findByText("join page for the link")).toBeTruthy();
  });

  it("shows the error and stays when the field is empty", async () => {
    const user = userEvent.setup();
    renderForm();
    await user.click(screen.getByRole("button", { name: "ดูก่อนเข้าร่วม" }));
    expect((await screen.findByRole("alert")).textContent).toContain(
      "ลิงก์ไม่ถูกต้อง ลองคัดลอกลิงก์จากเพื่อนอีกครั้ง",
    );
    expect(screen.queryByText("join page for the link")).toBeNull();
    expect(screen.getByLabelText("ลิงก์เชิญ").getAttribute("aria-invalid")).toBe("true");
  });

  it.each(["javascript:alert(1)", "https://example.org/", "https://example.org/join/", "hello"])(
    "shows the error and stays for %s",
    async (text) => {
      const user = userEvent.setup();
      renderForm();
      await user.type(screen.getByLabelText("ลิงก์เชิญ"), `${text}{Enter}`);
      expect((await screen.findByRole("alert")).textContent).toContain("ลิงก์ไม่ถูกต้อง");
      expect(screen.queryByText("join page for the link")).toBeNull();
    },
  );

  it("clears the error when the text changes, and works after a correction", async () => {
    const user = userEvent.setup();
    renderForm();
    const field = screen.getByLabelText("ลิงก์เชิญ");
    await user.type(field, "nope{Enter}");
    expect(await screen.findByRole("alert")).toBeTruthy();
    await user.clear(field);
    expect(screen.queryByRole("alert")).toBeNull();
    await user.type(field, `${TOKEN}{Enter}`);
    expect(await screen.findByText("join page for the link")).toBeTruthy();
  });
});
