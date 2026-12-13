// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { makeApiError } from "@/service/api-error";
import { renderWithProviders } from "@/test-utils";
import * as clubsApi from "../api/clubs-api";
import type { Club, ClubList } from "../api/clubs-api";
import { clubKeys } from "../api/use-clubs";
import { ClubHeader } from "./club-header";
import { ClubLoader } from "./club-loader";
import { ClubSettings } from "./club-settings";

vi.mock("../api/clubs-api");

const club: Club = {
  id: "c1",
  name: "วิ่งเช้า 3 กม.",
  description: null,
  emoji: "🏃",
  role: "member",
  memberCount: 5,
  maxMembers: 30,
  startDate: "2026-11-01",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-11-01" },
  pendingGoal: null,
  inviteToken: "tok123",
  today: "2026-11-25",
  myCheckIn: null,
};

const other: Club = { ...club, id: "c2", name: "อ่านหนังสือ", emoji: "📚" };

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

function renderClubRoute(c: Club) {
  const view = renderWithProviders(
    <Routes>
      <Route path="/clubs/:clubId" element={<ClubHeader club={c} />} />
      <Route path="/home" element={<h1>หน้าแรก</h1>} />
    </Routes>,
    { path: `/clubs/${c.id}` },
  );
  view.client.setQueryData<ClubList>(clubKeys.list(), { clubs: [c, other], maxClubs: 20 });
  view.client.setQueryData<Club>(clubKeys.detail(c.id), c);
  return view;
}

async function openLeaveDialog() {
  const user = userEvent.setup();
  await user.click(screen.getByRole("button", { name: "เมนูเพิ่มเติม" }));
  await user.click(screen.getByRole("menuitem", { name: "🚪 ออกจาก Club" }));
  return { user, dialog: screen.getByRole("dialog", { name: "ออกจาก Club นี้?" }) };
}

describe("leave club menu (PRD 6.2)", () => {
  it("is offered to a member through the ⋯ menu", async () => {
    renderClubRoute(club);
    const user = userEvent.setup();
    const more = screen.getByRole("button", { name: "เมนูเพิ่มเติม" });
    expect(screen.queryByRole("menu")).toBeNull();
    await user.click(more);
    expect(more.getAttribute("aria-expanded")).toBe("true");
    expect(
      within(screen.getByRole("menu")).getByRole("menuitem", { name: "🚪 ออกจาก Club" }),
    ).toBeTruthy();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("is not shown to the owner, who can't leave (BR-M4)", () => {
    renderClubRoute({ ...club, role: "owner" });
    expect(screen.queryByRole("button", { name: "เมนูเพิ่มเติม" })).toBeNull();
    expect(screen.queryByText("🚪 ออกจาก Club")).toBeNull();
  });
});

describe("leave club dialog (US-5.1)", () => {
  it("asks first and does nothing when the member changes their mind", async () => {
    renderClubRoute(club);
    const { user, dialog } = await openLeaveDialog();
    expect(dialog.textContent).toContain(
      "คุณจะไม่เห็นข้อมูลของ Club อีก ส่วน Check-in ที่เคยทำยังอยู่ให้เพื่อนเห็น กลับเข้ามาได้ด้วย Invite Link",
    );
    await user.click(within(dialog).getByRole("button", { name: "ยกเลิก" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(vi.mocked(clubsApi.leaveClub)).not.toHaveBeenCalled();
  });

  it("leaves, goes home with a toast and drops the club from my list", async () => {
    vi.mocked(clubsApi.leaveClub).mockResolvedValue(undefined);
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [other], maxClubs: 20 });
    const { client } = renderClubRoute(club);
    const { user, dialog } = await openLeaveDialog();
    await user.click(within(dialog).getByRole("button", { name: "ออกจาก Club" }));

    expect(await screen.findByRole("heading", { name: "หน้าแรก" })).toBeTruthy();
    expect(screen.getByRole("status").textContent).toBe("ออกจาก Club แล้ว");
    expect(vi.mocked(clubsApi.leaveClub).mock.calls[0]?.[0]).toBe("c1");
    expect(client.getQueryData<ClubList>(clubKeys.list())?.clubs.map((c) => c.id)).toEqual(["c2"]);
    expect(client.getQueryData(clubKeys.detail("c1"))).toBeUndefined();
  });

  it("goes home too when I had already left in another tab", async () => {
    vi.mocked(clubsApi.leaveClub).mockRejectedValue(
      makeApiError(404, "CLUB_NOT_FOUND", "ไม่พบ Club นี้ หรือคุณไม่ได้เป็นสมาชิก"),
    );
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [other], maxClubs: 20 });
    const { client } = renderClubRoute(club);
    const { user, dialog } = await openLeaveDialog();
    await user.click(within(dialog).getByRole("button", { name: "ออกจาก Club" }));

    expect(await screen.findByRole("heading", { name: "หน้าแรก" })).toBeTruthy();
    expect(client.getQueryData(clubKeys.detail("c1"))).toBeUndefined();
  });

  it("returns focus to the ⋯ button when the dialog closes", async () => {
    renderClubRoute(club);
    const { user, dialog } = await openLeaveDialog();
    await user.click(within(dialog).getByRole("button", { name: "ยกเลิก" }));
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "เมนูเพิ่มเติม" }));
  });

  it("stays on the club and shows the server's message when leaving fails", async () => {
    vi.mocked(clubsApi.leaveClub).mockRejectedValue(
      makeApiError(
        403,
        "CLUB_OWNER_CANNOT_LEAVE",
        "เจ้าของ Club ออกจาก Club ไม่ได้ ถ้าไม่อยากอยู่ต่อ ให้ลบ Club แทน",
      ),
    );
    renderClubRoute(club);
    const { user, dialog } = await openLeaveDialog();
    await user.click(within(dialog).getByRole("button", { name: "ออกจาก Club" }));

    expect((await within(dialog).findByRole("alert")).textContent).toContain(
      "เจ้าของ Club ออกจาก Club ไม่ได้",
    );
    expect(screen.queryByRole("heading", { name: "หน้าแรก" })).toBeNull();
  });
});

describe("owner settings", () => {
  it("explains that the owner deletes the club instead of leaving", () => {
    renderWithProviders(<ClubSettings club={{ ...club, role: "owner" }} />);
    expect(screen.getByText("Owner ออกจาก Club ไม่ได้ ถ้าไม่อยากอยู่ต่อ ให้ลบ Club แทน")).toBeTruthy();
  });
});

describe("a tab left open after leaving", () => {
  it("shows the existing not-found page on its next request (US-5.1 AC3)", async () => {
    vi.mocked(clubsApi.getClub)
      .mockResolvedValueOnce(club)
      .mockRejectedValueOnce(makeApiError(404, "CLUB_NOT_FOUND", "ไม่พบ Club นี้ หรือคุณไม่ได้เป็นสมาชิก"));
    const { client } = renderWithProviders(
      <ClubLoader clubId="c1">{(c) => <h1>{c.name}</h1>}</ClubLoader>,
    );
    expect(await screen.findByRole("heading", { name: "วิ่งเช้า 3 กม." })).toBeTruthy();

    await client.invalidateQueries({ queryKey: clubKeys.detail("c1") });

    expect(await screen.findByRole("heading", { name: "ไม่พบ Club นี้" })).toBeTruthy();
    expect(screen.queryByText("วิ่งเช้า 3 กม.")).toBeNull();
  });
});
