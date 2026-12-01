// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Avatar, initialOf, paletteIndexOf } from "@/components/avatar";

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
