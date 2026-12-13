// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, renderHook, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { makeApiError } from "@/service/api-error";
import { renderWithProviders } from "@/test-utils";
import * as clubsApi from "../api/clubs-api";
import type { Club, ClubList } from "../api/clubs-api";
import { clubKeys, useJoinClub } from "../api/use-clubs";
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

const title = "ออกจาก 🏃 วิ่งเช้า 3 กม.?";

/** The club page header as the app renders it: through ClubLoader. */
function renderClubRoute(c: Club) {
  vi.mocked(clubsApi.getClub).mockResolvedValue(c);
  const view = renderWithProviders(
    <Routes>
      <Route
        path="/clubs/:clubId"
        element={<ClubLoader clubId={c.id}>{(loaded) => <ClubHeader club={loaded} />}</ClubLoader>}
      />
      <Route path="/home" element={<h1>หน้าแรก</h1>} />
    </Routes>,
    { path: `/clubs/${c.id}` },
  );
  view.client.setQueryData<ClubList>(clubKeys.list(), { clubs: [c, other], maxClubs: 20 });
  view.client.setQueryData(["check-ins", "day", c.id], { today: "2026-11-25" });
  view.client.setQueryData(["check-ins", "day", other.id], { today: "2026-11-25" });
  return view;
}

async function openLeaveDialog() {
  const user = userEvent.setup();
  await user.click(await screen.findByRole("button", { name: "เมนูเพิ่มเติม" }));
  await user.click(screen.getByRole("button", { name: "🚪 ออกจาก Club" }));
  return { user, dialog: screen.getByRole("dialog", { name: title }) };
}

describe("leave club disclosure (PRD 6.2)", () => {
  it("shows the leave button to a member and Escape closes it back onto ⋯", async () => {
    renderClubRoute(club);
    const user = userEvent.setup();
    const more = await screen.findByRole("button", { name: "เมนูเพิ่มเติม" });
    expect(screen.queryByRole("button", { name: "🚪 ออกจาก Club" })).toBeNull();
    await user.click(more);
    expect(more.getAttribute("aria-expanded")).toBe("true");
    expect(screen.queryByRole("menu")).toBeNull();
    screen.getByRole("button", { name: "🚪 ออกจาก Club" }).focus();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("button", { name: "🚪 ออกจาก Club" })).toBeNull();
    expect(more.getAttribute("aria-expanded")).toBe("false");
    expect(document.activeElement).toBe(more);
  });

  it("closes when focus moves out of it", async () => {
    renderClubRoute(club);
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "เมนูเพิ่มเติม" }));
    await user.tab();
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "🚪 ออกจาก Club" }));
    await user.tab();
    expect(screen.queryByRole("button", { name: "🚪 ออกจาก Club" })).toBeNull();
  });

  it("is not shown to the owner, who can't leave (BR-M4)", async () => {
    renderClubRoute({ ...club, role: "owner" });
    expect(await screen.findByRole("link", { name: "⚙️ ตั้งค่า Club" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "เมนูเพิ่มเติม" })).toBeNull();
    expect(screen.queryByText("🚪 ออกจาก Club")).toBeNull();
  });
});

describe("leave club dialog (US-5.1)", () => {
  it("names the club, asks first and does nothing when the member changes their mind", async () => {
    renderClubRoute(club);
    const { user, dialog } = await openLeaveDialog();
    expect(dialog.textContent).toContain(
      "คุณจะดูข้อมูลของ Club นี้ไม่ได้อีก ส่วน Check-in ที่เคยทำจะยังอยู่ให้เพื่อนเห็น ถ้ากลับมาใหม่ด้วย Invite Link Streak จะเริ่มนับใหม่",
    );
    await user.click(within(dialog).getByRole("button", { name: "ยกเลิก" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(vi.mocked(clubsApi.leaveClub)).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "เมนูเพิ่มเติม" }));
  });

  it("leaves, goes home with a toast and forgets everything cached about the club", async () => {
    vi.mocked(clubsApi.leaveClub).mockResolvedValue(undefined);
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [other], maxClubs: 20 });
    const { client } = renderClubRoute(club);
    const { user, dialog } = await openLeaveDialog();
    await user.click(within(dialog).getByRole("button", { name: "ออกจาก Club" }));

    expect(await screen.findByRole("heading", { name: "หน้าแรก" })).toBeTruthy();
    expect(screen.getByRole("status").textContent).toBe("ออกจาก Club แล้ว");
    expect(vi.mocked(clubsApi.leaveClub).mock.calls[0]?.[0]).toBe("c1");
    expect(vi.mocked(clubsApi.getClub)).toHaveBeenCalledTimes(1);
    expect(client.getQueryData<ClubList>(clubKeys.list())?.clubs.map((c) => c.id)).toEqual(["c2"]);
    expect(client.getQueryData(clubKeys.detail("c1"))).toBeUndefined();
    expect(client.getQueryData(["check-ins", "day", "c1"])).toBeUndefined();
    expect(client.getQueryData(["check-ins", "day", "c2"])).toBeDefined();
  });

  it("can't be closed while leaving is in flight, then still goes home", async () => {
    let finish: (() => void) | undefined;
    vi.mocked(clubsApi.leaveClub).mockReturnValue(
      new Promise<void>((resolve) => {
        finish = resolve;
      }),
    );
    vi.mocked(clubsApi.listClubs).mockResolvedValue({ clubs: [other], maxClubs: 20 });
    renderClubRoute(club);
    const { user, dialog } = await openLeaveDialog();
    await user.click(within(dialog).getByRole("button", { name: "ออกจาก Club" }));

    expect(within(dialog).getByRole<HTMLButtonElement>("button", { name: "ยกเลิก" }).disabled).toBe(
      true,
    );
    expect(within(dialog).getByRole<HTMLButtonElement>("button", { name: "ปิด" }).disabled).toBe(
      true,
    );
    await user.keyboard("{Escape}");
    expect(screen.getByRole("dialog", { name: title })).toBeTruthy();

    finish?.();
    expect(await screen.findByRole("heading", { name: "หน้าแรก" })).toBeTruthy();
    expect(screen.getByRole("status").textContent).toBe("ออกจาก Club แล้ว");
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

describe("joining again (E13)", () => {
  it("drops what was cached from the old membership of that club only", async () => {
    vi.mocked(clubsApi.joinClub).mockResolvedValue(club);
    const client = new QueryClient();
    client.setQueryData(["check-ins", "day", "c1"], { yesterday: { canBackdate: true } });
    client.setQueryData(["progress", "club", "c1"], { streak: 3 });
    client.setQueryData(["check-ins", "day", "c2"], { yesterday: { canBackdate: true } });
    const { result } = renderHook(() => useJoinClub(), {
      wrapper: ({ children }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
      ),
    });

    await result.current.mutateAsync("tok123");

    expect(client.getQueryData(["check-ins", "day", "c1"])).toBeUndefined();
    expect(client.getQueryData(["progress", "club", "c1"])).toBeUndefined();
    expect(client.getQueryData(["check-ins", "day", "c2"])).toBeDefined();
    expect(client.getQueryData(clubKeys.detail("c1"))).toEqual(club);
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
