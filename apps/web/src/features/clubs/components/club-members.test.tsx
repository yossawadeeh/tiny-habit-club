// @vitest-environment jsdom
import { cleanup, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { makeApiError } from "@/service/api-error";
import { renderWithProviders } from "@/test-utils";
import * as clubsApi from "../api/clubs-api";
import type { Club, Member } from "../api/clubs-api";
import { clubKeys } from "../api/use-clubs";
import { ClubMembers } from "./club-members";

vi.mock("../api/clubs-api");

const club: Club = {
  id: "c1",
  name: "วิ่งเช้า 3 กม.",
  description: null,
  emoji: "🏃",
  role: "owner",
  memberCount: 3,
  maxMembers: 30,
  startDate: "2026-10-01",
  goal: { type: "weekly", target: 3, effectiveFrom: "2026-10-01" },
  pendingGoal: null,
  inviteToken: "tok-old",
  today: "2026-11-25",
  myCheckIn: null,
};

const members: Member[] = [
  {
    id: "u-mind",
    displayName: "มายด์",
    avatarUrl: null,
    role: "owner",
    joinedOn: "2026-10-01",
    isMe: true,
  },
  {
    id: "u-june",
    displayName: "จูน",
    avatarUrl: null,
    role: "member",
    joinedOn: "2026-11-02",
    isMe: false,
  },
  {
    id: "u-ton",
    displayName: "ต้น",
    avatarUrl: null,
    role: "member",
    joinedOn: "2026-10-03",
    isMe: false,
  },
];

const withoutJune = members.filter((m) => m.id !== "u-june");

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

function rowOf(name: string): HTMLElement {
  const row = screen.getByText(name).closest("li");
  if (!row) throw new Error(`no row for ${name}`);
  return row;
}

async function openRemoveDialog(name: string) {
  const user = userEvent.setup();
  await screen.findByText(name);
  await user.click(within(rowOf(name)).getByRole("button", { name: `ลบออก ${name}` }));
  return { user, dialog: screen.getByRole("dialog", { name: `ลบ ${name} ออกจาก Club?` }) };
}

describe("member list in settings (Look D club-settings.dc.html)", () => {
  it("shows every member with the owner badge and the join day, and no remove for the owner", async () => {
    vi.mocked(clubsApi.listMembers).mockResolvedValue(members);
    renderWithProviders(<ClubMembers club={club} />);

    expect(screen.getByRole("heading", { name: "👥 สมาชิก 3/30" })).toBeTruthy();
    expect(await screen.findByText("มายด์ (คุณ)")).toBeTruthy();
    expect(within(rowOf("มายด์ (คุณ)")).getByText("👑 Owner")).toBeTruthy();
    expect(within(rowOf("มายด์ (คุณ)")).queryByRole("button")).toBeNull();
    expect(within(rowOf("จูน")).getByText("เข้าร่วม จ. 2 พ.ย. 2569")).toBeTruthy();
    expect(within(rowOf("ต้น")).getByRole("button", { name: "ลบออก ต้น" })).toBeTruthy();
    expect(vi.mocked(clubsApi.listMembers).mock.calls[0]?.[0]).toBe("c1");
  });

  it("shows an error with a retry when the list can't load", async () => {
    vi.mocked(clubsApi.listMembers)
      .mockRejectedValueOnce(makeApiError(500, "INTERNAL", "เกิดข้อผิดพลาด กรุณาลองใหม่อีกครั้ง"))
      .mockResolvedValueOnce(members);
    renderWithProviders(<ClubMembers club={club} />);
    const user = userEvent.setup();
    expect((await screen.findByRole("alert")).textContent).toContain("เกิดข้อผิดพลาด");
    await user.click(screen.getByRole("button", { name: "ลองใหม่" }));
    expect(await screen.findByText("จูน")).toBeTruthy();
  });
});

describe("remove member dialog (US-5.2)", () => {
  it("asks first, with the reset-link box ticked by default ([C #38])", async () => {
    vi.mocked(clubsApi.listMembers).mockResolvedValue(members);
    renderWithProviders(<ClubMembers club={club} />);
    const { user, dialog } = await openRemoveDialog("จูน");

    expect(dialog.textContent).toContain(
      "จูนจะถูกตัดออกจาก Club ทันที ส่วน Check-in และข้อความเดิมยังอยู่ให้สมาชิกที่เหลือเห็น",
    );
    expect(dialog.textContent).toContain(
      "ถ้าไม่รีเซ็ต จูนยังใช้ลิงก์เดิมกลับเข้ามาได้ · ถ้ารีเซ็ต ลิงก์เดิมที่ส่งให้คนอื่นไว้จะใช้ไม่ได้ด้วย",
    );
    expect(
      within(dialog).getByRole<HTMLInputElement>("checkbox", { name: "🔄 รีเซ็ต Invite Link ด้วย" })
        .checked,
    ).toBe(true);
    await user.click(within(dialog).getByRole("button", { name: "ยกเลิก" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(vi.mocked(clubsApi.removeMember)).not.toHaveBeenCalled();
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "ลบออก จูน" }));
  });

  it("removes with a new link, updates the list, the club and shows a toast", async () => {
    vi.mocked(clubsApi.listMembers).mockResolvedValueOnce(members).mockResolvedValue(withoutJune);
    vi.mocked(clubsApi.removeMember).mockResolvedValue({
      ...club,
      memberCount: 2,
      inviteToken: "tok-new",
    });
    const { client } = renderWithProviders(<ClubMembers club={club} />);
    client.setQueryData(["progress", "club", "c1"], { members: 3 });
    const { user, dialog } = await openRemoveDialog("จูน");
    await user.click(within(dialog).getByRole("button", { name: "ลบออก" }));

    expect((await screen.findByRole("status")).textContent).toBe("ลบ จูน ออกจาก Club แล้ว");
    expect(client.getQueryState(["progress", "club", "c1"])?.isInvalidated).toBe(true);
    expect(vi.mocked(clubsApi.removeMember).mock.calls[0]).toEqual(["c1", "u-june", true]);
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.queryByText("จูน")).toBeNull();
    await vi.waitFor(() => {
      expect(document.activeElement).toBe(screen.getByRole("heading", { name: "👥 สมาชิก 3/30" }));
    });
    const cached = client.getQueryData<Club>(clubKeys.detail("c1"));
    expect([cached?.memberCount, cached?.inviteToken]).toEqual([2, "tok-new"]);
  });

  it("keeps the link when the box is unticked", async () => {
    vi.mocked(clubsApi.listMembers).mockResolvedValue(members);
    vi.mocked(clubsApi.removeMember).mockResolvedValue({ ...club, memberCount: 2 });
    renderWithProviders(<ClubMembers club={club} />);
    const { user, dialog } = await openRemoveDialog("ต้น");
    await user.click(within(dialog).getByRole("checkbox", { name: "🔄 รีเซ็ต Invite Link ด้วย" }));
    await user.click(within(dialog).getByRole("button", { name: "ลบออก" }));

    await vi.waitFor(() => {
      expect(vi.mocked(clubsApi.removeMember).mock.calls[0]).toEqual(["c1", "u-ton", false]);
    });
  });

  it("can't be closed while the removal is in flight", async () => {
    let finish: ((c: Club) => void) | undefined;
    vi.mocked(clubsApi.listMembers).mockResolvedValue(members);
    vi.mocked(clubsApi.removeMember).mockReturnValue(
      new Promise<Club>((resolve) => {
        finish = resolve;
      }),
    );
    renderWithProviders(<ClubMembers club={club} />);
    const { user, dialog } = await openRemoveDialog("จูน");
    await user.click(within(dialog).getByRole("button", { name: "ลบออก" }));

    expect(within(dialog).getByRole<HTMLButtonElement>("button", { name: "ยกเลิก" }).disabled).toBe(
      true,
    );
    await user.keyboard("{Escape}");
    expect(screen.getByRole("dialog")).toBeTruthy();
    finish?.({ ...club, memberCount: 2 });
    expect((await screen.findByRole("status")).textContent).toBe("ลบ จูน ออกจาก Club แล้ว");
  });

  it("shows the server's message and refreshes the list when the member is already gone", async () => {
    vi.mocked(clubsApi.listMembers).mockResolvedValueOnce(members).mockResolvedValue(withoutJune);
    vi.mocked(clubsApi.removeMember).mockRejectedValue(
      makeApiError(404, "MEMBER_NOT_FOUND", "ไม่พบสมาชิกคนนี้ใน Club"),
    );
    renderWithProviders(<ClubMembers club={club} />);
    const { user, dialog } = await openRemoveDialog("จูน");
    await user.click(within(dialog).getByRole("button", { name: "ลบออก" }));

    expect((await within(dialog).findByRole("alert")).textContent).toContain("ไม่พบสมาชิกคนนี้ใน Club");
    await vi.waitFor(() => {
      expect(vi.mocked(clubsApi.listMembers)).toHaveBeenCalledTimes(2);
    });
    await vi.waitFor(() => {
      expect(screen.queryByRole("button", { name: "ลบออก จูน" })).toBeNull();
    });
    await user.click(within(dialog).getByRole("button", { name: "ยกเลิก" }));
    await vi.waitFor(() => {
      expect(document.activeElement).toBe(screen.getByRole("heading", { name: "👥 สมาชิก 3/30" }));
    });
  });
});
