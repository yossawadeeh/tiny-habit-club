import { expect, test, type Page, type WebSocket } from "@playwright/test";
import { ACCOUNTS, createClub, deleteE2EClubs, joinClub, signedInContext } from "./helpers";

interface Envelope<T> {
  data: { item: T };
}

/**
 * Opens the club page and returns its open WebSocket (through the Vite proxy,
 * as in dev). React's StrictMode opens and closes one first in dev: skip it.
 */
async function openClubPage(page: Page, clubId: string): Promise<WebSocket> {
  const sockets: WebSocket[] = [];
  page.on("websocket", (ws) => {
    if (ws.url().endsWith(`/clubs/${clubId}/ws`)) sockets.push(ws);
  });
  await page.goto(`/clubs/${clubId}`);
  await expect(page.getByRole("heading", { name: "☀️ วันนี้ของ Club" })).toBeVisible();
  await expect.poll(() => sockets.filter((ws) => !ws.isClosed()).length).toBe(1);
  const open = sockets.find((ws) => !ws.isClosed());
  if (!open) throw new Error("no open socket");
  return open;
}

// RT-W9, E5, E17 (task 039): a member has the club open in two tabs when the
// owner removes them. Within 2 seconds both tabs' WebSockets get
// access.revoked and close, and the page shows the dialog of task 049.
test.describe("club WebSocket closed when access is lost (RT-W9)", () => {
  test.afterEach(async ({ browser }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    await deleteE2EClubs(owner.request);
    await owner.close();
  });

  test("both tabs of a removed member are told and closed within 2 seconds", async ({
    browser,
  }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const club = await createClub(owner.request);
    await joinClub(friend.request, club);
    const me = await friend.request.get("/api/auth/me");
    const friendId = ((await me.json()) as Envelope<{ id: string }>).data.item.id;

    const tabs = [await friend.newPage(), await friend.newPage()];
    const sockets = [await openClubPage(tabs[0], club.id), await openClubPage(tabs[1], club.id)];
    const revoked = sockets.map((ws) =>
      ws.waitForEvent("framereceived", {
        predicate: (f) => String(f.payload).includes('"access.revoked"'),
        timeout: 2000,
      }),
    );
    const closed = sockets.map((ws) => ws.waitForEvent("close", { timeout: 2000 }));

    // The 2 seconds include the DELETE round trip.
    const startedAt = Date.now();
    const res = await owner.request.delete(
      `/api/clubs/${club.id}/members/${friendId}?resetInvite=true`,
    );
    expect(res.ok(), await res.text()).toBe(true);
    const frames = await Promise.all(revoked);
    await Promise.all(closed);
    expect(Date.now() - startedAt).toBeLessThan(2000);
    for (const f of frames) {
      expect(JSON.parse(String(f.payload))).toEqual({
        type: "access.revoked",
        payload: { reason: "removed" },
      });
    }
    for (const tab of tabs) {
      await expect(tab.getByRole("dialog", { name: "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว" })).toBeVisible();
    }
  });
});
