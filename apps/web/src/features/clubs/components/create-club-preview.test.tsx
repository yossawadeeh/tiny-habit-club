// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { CreateClubForm } from "./create-club-form";
import * as clubsApi from "../api/clubs-api";

vi.mock("../api/clubs-api");

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

function setup() {
  vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [], maxClubs: 20 });
  renderWithProviders(<CreateClubForm onCreated={vi.fn()} />);
  return {
    user: userEvent.setup(),
    preview: () => screen.getByRole("complementary", { name: "ตัวอย่างการ์ด" }),
  };
}

describe("Create club preview is the real Home card (C #73)", () => {
  it("shows a weekly club the way Home does, with the form's default goal", () => {
    const { preview } = setup();
    const text = preview().textContent;
    expect(text).toContain("ชื่อ Club");
    expect(text).toContain("🎯 อย่างน้อย 3 ครั้ง/สัปดาห์");
    expect(text).toContain("สัปดาห์นี้ของฉัน");
    expect(text).toContain("วันนี้ยังไม่ทำ");
    expect(text).toContain("0/3 ครั้ง");
    expect(text).toContain("🔥 Streak 0 สัปดาห์");
    expect(text).toContain("👥 วันนี้ทำแล้ว 0/1 คน");
    expect(text).toContain("👑 เจ้าของ");
    // The same yellow "today not done" card as Home.
    expect(preview().querySelector("section")?.className).toContain("bg-sun");
  });

  it("shows daily as 0/1 with the วัน unit", async () => {
    const { user, preview } = setup();
    await user.click(screen.getByRole("radio", { name: "☀️ ทุกวัน" }));
    const text = preview().textContent;
    expect(text).toContain("🎯 ทุกวัน");
    expect(text).toContain("วันนี้ของฉัน");
    expect(text).toContain("0/1 ครั้ง");
    expect(text).toContain("🔥 Streak 0 วัน");
  });

  it("shows monthly with the chosen target and the เดือน unit", async () => {
    const { user, preview } = setup();
    await user.click(screen.getByRole("radio", { name: "🗓️ ต่อเดือน" }));
    await user.click(screen.getByRole("button", { name: "เพิ่ม" }));
    const target = Number(screen.getByLabelText("จำนวนครั้ง").textContent);
    const text = preview().textContent;
    expect(text).toContain(`🎯 อย่างน้อย ${String(target)} ครั้ง/เดือน`);
    expect(text).toContain("เดือนนี้ของฉัน");
    expect(text).toContain(`0/${String(target)} ครั้ง`);
    expect(text).toContain("🔥 Streak 0 เดือน");
  });

  it("follows the typed name and the picked emoji, and falls back to the placeholder", async () => {
    const { user, preview } = setup();
    const name = screen.getByLabelText("Habit ที่จะทำ (ชื่อ Club)");
    await user.type(name, "  วิ่งเช้า ");
    await user.click(screen.getByRole("radio", { name: "วิ่ง" }));
    expect(within(preview()).getByRole("heading").textContent).toBe("🏃 วิ่งเช้า");
    expect(preview().textContent).not.toContain("ชื่อ Club");

    await user.clear(name);
    expect(within(preview()).getByRole("heading").textContent).toContain("ชื่อ Club");
  });

  it("is not clickable: no link or button inside, and the card is inert", () => {
    const { preview } = setup();
    expect(within(preview()).queryByRole("link")).toBeNull();
    expect(within(preview()).queryByRole("button")).toBeNull();
    const card = preview().querySelector("section");
    expect(card?.closest("[inert]")).not.toBeNull();
    // The static stand-ins keep the look of Home's two actions.
    expect(preview().textContent).toContain("✓ Check-in วันนี้");
    expect(preview().textContent).toContain("ดู Club");
  });

  it("does not use Home's entrance animation or hover lift", () => {
    const { preview } = setup();
    const className = preview().querySelector("section")?.className ?? "";
    expect(className).not.toContain("hover-lift");
  });
});
