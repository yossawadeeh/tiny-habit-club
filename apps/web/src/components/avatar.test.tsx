// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Avatar, initialOf, paletteIndexOf } from "@/components/avatar";
import { mockReducedMotion } from "@/test-utils";

afterEach(cleanup);

describe("Avatar", () => {
  it("shows the profile picture when the user has one", () => {
    render(<Avatar name="มายด์" src="https://example.test/a.webp" />);
    const img = screen.getByRole("img", { name: "มายด์" });
    expect(img.tagName).toBe("IMG");
    expect(img.getAttribute("src")).toBe("https://example.test/a.webp");
  });

  it("shows the first letter of the name when there is no picture", () => {
    render(<Avatar name="มายด์" />);
    const avatar = screen.getByRole("img", { name: "มายด์" });
    expect(avatar.tagName).toBe("SPAN");
    expect(avatar.textContent).toBe("ม");
  });

  it("adds a green dot and says so when the member is online (US-11.1 AC2)", () => {
    const { container, rerender } = render(<Avatar name="ต้น" online />);
    expect(screen.getByRole("img", { name: "ต้น (ออนไลน์)" })).toBeTruthy();
    expect(container.querySelector("[data-online-dot]")).not.toBeNull();
    rerender(<Avatar name="ต้น" src="https://example.test/a.webp" online />);
    expect(screen.getByRole("img", { name: "ต้น (ออนไลน์)" }).tagName).toBe("IMG");
    rerender(<Avatar name="ต้น" online={false} />);
    expect(screen.getByRole("img", { name: "ต้น" })).toBeTruthy();
    expect(container.querySelector("[data-online-dot]")).toBeNull();
  });
});

describe("initialOf", () => {
  it("uses the base Thai letter without vowel or tone marks, and keeps emoji whole", () => {
    expect(initialOf("ฟ้า")).toBe("ฟ");
    expect(initialOf("กิ๊ฟ")).toBe("ก");
    expect(initialOf("🏃‍♀️ วิ่ง")).toBe("🏃‍♀️");
  });

  it("ignores surrounding spaces and falls back to ? for an empty name", () => {
    expect(initialOf("  ต้น ")).toBe("ต");
    expect(initialOf("   ")).toBe("?");
  });
});

describe("paletteIndexOf", () => {
  it("gives the same color to the same name every time", () => {
    expect(paletteIndexOf("มายด์")).toBe(paletteIndexOf("มายด์"));
  });
});

describe("Avatar online dot motion (PRD 7.1 M6)", () => {
  it("blinks only when it just came online", () => {
    render(<Avatar name="ต้น" online justOnline />);
    expect(document.querySelector("[data-online-dot]")?.className).toContain("animate-blink");
    cleanup();
    render(<Avatar name="ต้น" online />);
    expect(document.querySelector("[data-online-dot]")?.className).not.toContain("animate-blink");
  });

  it("does not blink under reduced motion", () => {
    const restore = mockReducedMotion(true);
    render(<Avatar name="ต้น" online justOnline />);
    expect(document.querySelector("[data-online-dot]")).not.toBeNull();
    expect(document.querySelector(".animate-blink")).toBeNull();
    restore();
  });
});
