// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { TextField } from "@/components/text-field";

afterEach(cleanup);

describe("TextField password visibility", () => {
  it("starts hidden and toggles between shown and hidden", async () => {
    const user = userEvent.setup();
    render(<TextField label="รหัสผ่าน" type="password" />);
    const input = screen.getByLabelText("รหัสผ่าน");
    const toggle = screen.getByRole("button", { name: "แสดงรหัสผ่าน" });

    expect(input.getAttribute("type")).toBe("password");
    expect(toggle.getAttribute("aria-pressed")).toBe("false");

    await user.click(toggle);
    expect(input.getAttribute("type")).toBe("text");
    expect(toggle.getAttribute("aria-pressed")).toBe("true");

    await user.click(toggle);
    expect(input.getAttribute("type")).toBe("password");
    expect(toggle.getAttribute("aria-pressed")).toBe("false");
  });

  it("toggles each password field independently", async () => {
    const user = userEvent.setup();
    render(
      <>
        <TextField label="รหัสผ่าน" type="password" />
        <TextField label="ยืนยันรหัสผ่าน" type="password" />
      </>,
    );
    const [first] = screen.getAllByRole("button", { name: "แสดงรหัสผ่าน" });

    await user.click(first);
    expect(screen.getByLabelText("รหัสผ่าน").getAttribute("type")).toBe("text");
    expect(screen.getByLabelText("ยืนยันรหัสผ่าน").getAttribute("type")).toBe("password");
  });

  it("does not submit the form when the toggle is pressed", async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn((e: { preventDefault: () => void }) => {
      e.preventDefault();
    });
    render(
      <form onSubmit={onSubmit}>
        <TextField label="รหัสผ่าน" type="password" />
      </form>,
    );

    await user.click(screen.getByRole("button", { name: "แสดงรหัสผ่าน" }));
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it("can be toggled from the keyboard", async () => {
    const user = userEvent.setup();
    render(<TextField label="รหัสผ่าน" type="password" />);

    await user.tab();
    await user.tab();
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "แสดงรหัสผ่าน" }));
    await user.keyboard("{Enter}");
    expect(screen.getByLabelText("รหัสผ่าน").getAttribute("type")).toBe("text");
  });

  it("keeps mobile keyboards from changing the password while it is shown", async () => {
    const user = userEvent.setup();
    render(<TextField label="รหัสผ่าน" type="password" />);
    await user.click(screen.getByRole("button", { name: "แสดงรหัสผ่าน" }));
    const input = screen.getByLabelText("รหัสผ่าน");

    expect(input.getAttribute("type")).toBe("text");
    expect(input.getAttribute("autocapitalize")).toBe("none");
    expect(input.getAttribute("autocorrect")).toBe("off");
    expect(input.getAttribute("spellcheck")).toBe("false");
  });

  it("shows no toggle on fields that are not passwords", () => {
    render(<TextField label="Email" type="email" />);
    expect(screen.queryByRole("button")).toBeNull();
  });
});
