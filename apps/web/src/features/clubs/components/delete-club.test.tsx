// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { makeApiError } from "@/service/api-error";
import { renderWithProviders } from "@/test-utils";
import * as clubsApi from "../api/clubs-api";
import type { Club, ClubList } from "../api/clubs-api";
import { clubKeys } from "../api/use-clubs";
import { ClubLoader } from "./club-loader";
import { ClubSettings } from "./club-settings";

vi.mock("../api/clubs-api");

const club: Club = {
  id: "c1",
  name: "วิ่งเช้า 3 กม.",
  description: null,
  emoji: "🏃",
  role: "owner",
  memberCount: 3,
  maxMembers: 30,
  startDate: "2026-11-01",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-01" },
  pendingGoal: null,
  inviteToken: "tok123",
  today: "2026-11-25",
  myCheckIn: null,
};

const other: Club = { ...club, id: "c2", name: "อ่านหนังสือ", emoji: "📚" };

beforeEach(() => {
  vi.mocked(clubsApi.listMembers).mockResolvedValue([]);
});

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

/** The settings page as the app renders it: through ClubLoader. */
function renderSettings() {
  vi.mocked(clubsApi.getClub).mockResolvedValue(club);
  const view = renderWithProviders(
    <Routes>
      <Route
        path="/clubs/:clubId/settings"
        element={<ClubLoader clubId="c1">{(c) => <ClubSettings club={c} />}</ClubLoader>}
      />
      <Route path="/home" element={<h1>หน้าแรก</h1>} />
    </Routes>,
    { path: "/clubs/c1/settings" },
  );
  view.client.setQueryData<ClubList>(clubKeys.list(), { clubs: [club, other], maxClubs: 20 });
  view.client.setQueryData(["check-ins", "day", "c1"], { today: "2026-11-25" });
  view.client.setQueryData(["progress", "club", "c1"], { streak: 3 });
  view.client.setQueryData(["check-ins", "day", "c2"], { today: "2026-11-25" });
  return view;
}

async function deleteSection() {
  const section = await screen.findByRole("region", { name: "🗑️ ลบ Club" });
  return {
    section,
    input: within(section).getByLabelText<HTMLInputElement>("พิมพ์ชื่อ Club เพื่อยืนยัน"),
    button: within(section).getByRole<HTMLButtonElement>("button", { name: "ลบ Club ถาวร" }),
  };
}

describe("delete club section (US-5.3)", () => {
  it("warns, carries the owner hint and suggests the name to type", async () => {
    renderSettings();
    const { section, input } = await deleteSection();
    expect(section.textContent).toContain("ข้อมูลทั้งหมดจะถูกลบถาวร");
    expect(
      within(section).getByText("Owner ออกจาก Club ไม่ได้ ถ้าไม่อยากอยู่ต่อ ให้ลบ Club แทน"),
    ).toBeTruthy();
    expect(input.placeholder).toBe("วิ่งเช้า 3 กม.");
    expect(input.getAttribute("autocapitalize")).toBe("none");
    expect(input.getAttribute("autocorrect")).toBe("off");
  });

  it("enables the button only when the name matches after trimming both ends ([C #39])", async () => {
    renderSettings();
    const user = userEvent.setup();
    const { input, button } = await deleteSection();
    expect(button.disabled).toBe(true);
    await user.type(input, "วิ่งเช้า 3 กม");
    expect(button.disabled).toBe(true);
    await user.clear(input);
    await user.type(input, "วิ่งเช้า 3 กม. ไหม");
    expect(button.disabled).toBe(true);
    await user.clear(input);
    await user.type(input, "  วิ่งเช้า 3 กม.  ");
    expect(button.disabled).toBe(false);
    await user.click(button);
    expect(vi.mocked(clubsApi.deleteClub)).toHaveBeenCalledWith("c1", "วิ่งเช้า 3 กม.");
  });

  it("trims the same characters as the API, a pasted byte order mark included", async () => {
    renderSettings();
    const user = userEvent.setup();
    const { input, button } = await deleteSection();
    await user.click(input);
    await user.paste("\uFEFFวิ่งเช้า 3 กม.\u0085");
    expect(button.disabled).toBe(false);
    await user.click(button);
    expect(vi.mocked(clubsApi.deleteClub)).toHaveBeenCalledWith("c1", "วิ่งเช้า 3 กม.");
  });

  it("deletes, goes home with a toast and forgets everything cached about the club", async () => {
    vi.mocked(clubsApi.deleteClub).mockResolvedValue(undefined);
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [other], maxClubs: 20 });
    const { client } = renderSettings();
    const user = userEvent.setup();
    const { input, button } = await deleteSection();
    await user.type(input, "วิ่งเช้า 3 กม.");
    await user.click(button);

    expect(await screen.findByRole("heading", { name: "หน้าแรก" })).toBeTruthy();
    expect(screen.getByRole("status").textContent).toBe("ลบ Club แล้ว");
    expect(vi.mocked(clubsApi.getClub)).toHaveBeenCalledTimes(1);
    expect(client.getQueryData<ClubList>(clubKeys.list())?.clubs.map((c) => c.id)).toEqual(["c2"]);
    expect(client.getQueryData(clubKeys.detail("c1"))).toBeUndefined();
    expect(client.getQueryData(["check-ins", "day", "c1"])).toBeUndefined();
    expect(client.getQueryData(["progress", "club", "c1"])).toBeUndefined();
    expect(client.getQueryData(["check-ins", "day", "c2"])).toBeDefined();
  });

  it("locks the form while deleting", async () => {
    let finish: (() => void) | undefined;
    vi.mocked(clubsApi.deleteClub).mockReturnValue(
      new Promise<void>((resolve) => {
        finish = resolve;
      }),
    );
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [other], maxClubs: 20 });
    renderSettings();
    const user = userEvent.setup();
    const { section, input, button } = await deleteSection();
    await user.type(input, "วิ่งเช้า 3 กม.");
    await user.click(button);

    const busy = within(section).getByRole<HTMLButtonElement>("button", { name: "กำลังลบ…" });
    // aria-disabled, not disabled: a disabled button would drop focus to the page.
    expect(busy.getAttribute("aria-disabled")).toBe("true");
    expect(busy.disabled).toBe(false);
    expect(input.readOnly).toBe(true);
    await user.click(busy);
    expect(vi.mocked(clubsApi.deleteClub)).toHaveBeenCalledTimes(1);
    finish?.();
    expect(await screen.findByRole("heading", { name: "หน้าแรก" })).toBeTruthy();
  });

  it("keeps the name field focusable while sending with Enter, and editable after an error", async () => {
    let fail: ((err: unknown) => void) | undefined;
    vi.mocked(clubsApi.deleteClub).mockReturnValue(
      new Promise<void>((_, reject) => {
        fail = reject;
      }),
    );
    renderSettings();
    const user = userEvent.setup();
    const { section, input } = await deleteSection();
    await user.type(input, "วิ่งเช้า 3 กม.{Enter}");

    // readOnly, not disabled: a browser drops focus to the page when the
    // focused field becomes disabled (jsdom doesn't, so check the attributes).
    expect(input.disabled).toBe(false);
    expect(input.readOnly).toBe(true);
    expect(input.getAttribute("aria-disabled")).toBe("true");
    await user.type(input, "x");
    expect(input.value).toBe("วิ่งเช้า 3 กม.");

    fail?.(makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด ลองใหม่อีกครั้ง"));
    expect(await within(section).findByRole("alert")).toBeTruthy();
    expect(input.readOnly).toBe(false);
    expect(input.getAttribute("aria-disabled")).toBeNull();
  });

  it("goes home too when the club was already deleted in another tab", async () => {
    vi.mocked(clubsApi.deleteClub).mockRejectedValue(
      makeApiError(404, "CLUB_NOT_FOUND", "ไม่พบ Club นี้ หรือคุณไม่ได้เป็นสมาชิก"),
    );
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [other], maxClubs: 20 });
    const { client } = renderSettings();
    const user = userEvent.setup();
    const { input, button } = await deleteSection();
    await user.type(input, "วิ่งเช้า 3 กม.");
    await user.click(button);

    expect(await screen.findByRole("heading", { name: "หน้าแรก" })).toBeTruthy();
    expect(screen.getByRole("status").textContent).toBe("ลบ Club แล้ว");
    expect(client.getQueryData(clubKeys.detail("c1"))).toBeUndefined();
  });

  it("stays and shows the server's message when the delete is refused", async () => {
    vi.mocked(clubsApi.deleteClub).mockRejectedValue(
      makeApiError(
        400,
        "CLUB_DELETE_NAME_MISMATCH",
        "ชื่อ Club ไม่ตรง พิมพ์ชื่อ Club ให้ตรงทุกตัวอักษรเพื่อยืนยัน",
      ),
    );
    renderSettings();
    const user = userEvent.setup();
    const { section, input, button } = await deleteSection();
    await user.type(input, "วิ่งเช้า 3 กม.");
    await user.click(button);

    expect((await within(section).findByRole("alert")).textContent).toContain("ชื่อ Club ไม่ตรง");
    expect(screen.queryByRole("heading", { name: "หน้าแรก" })).toBeNull();
    expect(button.disabled).toBe(false);
  });
});
