import { expect, test, type Page, type WebSocket, type WebSocketRoute } from "@playwright/test";
import { ACCOUNTS, createClub, deleteE2EClubs, joinClub, signedInContext } from "./helpers";

/** Opens the club page on its Chat and waits for its open WebSocket (StrictMode opens one first in dev: skipped). */
async function openChat(page: Page, clubId: string): Promise<WebSocket> {
  const sockets: WebSocket[] = [];
  page.on("websocket", (ws) => {
    if (ws.url().endsWith(`/clubs/${clubId}/ws`)) sockets.push(ws);
  });
  await page.goto(`/clubs/${clubId}`);
  await expect(page.getByRole("heading", { name: "💬 Chat" })).toBeVisible();
  await expect.poll(() => sockets.filter((ws) => !ws.isClosed()).length).toBe(1);
  const open = sockets.find((ws) => !ws.isClosed());
  if (!open) throw new Error("no open socket");
  // Chat delivery starts with chat.resume once the history is in.
  await expect(page.getByText("ทักทายเพื่อนใน Club เป็นคนแรก 👋")).toBeVisible();
  return open;
}

const messages = (page: Page) =>
  page.getByRole("list", { name: "ข้อความใน Chat" }).getByRole("listitem");

async function send(page: Page, text: string) {
  await page.getByLabel("พิมพ์ข้อความ").fill(text);
  await page.getByLabel("พิมพ์ข้อความ").press("Enter");
}

// F10 (task 040): two members chat live; B's connection drops while A sends
// 20 messages, and when B is back all 20 arrive in order, once each, without
// reloading the page (E8, RT-W6); a refresh shows the same (source of truth).
test.describe("club chat (US-10.1)", () => {
  test.afterEach(async ({ browser }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    await deleteE2EClubs(owner.request);
    await owner.close();
  });

  test("two members chat, and the one who was offline gets everything in order", async ({
    browser,
  }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const club = await createClub(owner.request);
    await joinClub(friend.request, club);
    const a = await owner.newPage();
    const b = await friend.newPage();
    // B's socket goes through the test, which can cut it like a lost network.
    let offline = false;
    let bRoute: { page: WebSocketRoute; server: WebSocketRoute } | null = null;
    await b.routeWebSocket(/\/clubs\/[^/]+\/ws$/, (ws) => {
      if (offline) {
        void ws.close({ code: 1006 });
        return;
      }
      bRoute = { page: ws, server: ws.connectToServer() };
    });
    await openChat(a, club.id);
    const bSocket = await openChat(b, club.id);

    await send(a, "ไปวิ่งกัน 🏃 https://example.com");
    await expect(messages(b)).toHaveText([/ไปวิ่งกัน 🏃 https:\/\/example.com/]);
    await expect(messages(a).getByText(/ส่งแล้ว/)).toBeVisible();
    await send(b, "ไปสิ");
    await expect(messages(a)).toHaveText([/ไปวิ่งกัน/, /ไปสิ/]);
    await expect(messages(b).getByRole("link")).toHaveCount(0); // URLs are plain text (AC2)

    // B goes offline: its connection drops, and reconnecting fails until it is back.
    const dropped = bSocket.waitForEvent("close");
    offline = true;
    await friend.setOffline(true);
    const cut = bRoute as { page: WebSocketRoute; server: WebSocketRoute } | null;
    await cut?.server.close();
    await cut?.page.close({ code: 1006 });
    await dropped;
    await expect(b.getByRole("status").filter({ hasText: "กำลังเชื่อมต่อใหม่…" })).toBeVisible();
    for (let i = 1; i <= 20; i++) {
      await send(a, `ข้อความ ${String(i)}`);
      await expect(
        messages(a)
          .nth(i + 1)
          .getByText(/ส่งแล้ว/),
      ).toBeVisible();
    }
    await expect(messages(b)).toHaveCount(2);

    offline = false;
    await friend.setOffline(false);
    const expected = [
      /ไปวิ่งกัน/,
      /ไปสิ/,
      ...Array.from({ length: 20 }, (_, i) => new RegExp(`ข้อความ ${String(i + 1)}$`)),
    ];
    await expect(messages(b)).toHaveText(expected, { timeout: 15_000 });

    // Live again after the resume, and a refresh shows the same.
    await send(a, "กลับมาแล้ว");
    await expect(messages(b)).toHaveCount(23);
    await b.reload();
    await expect(messages(b)).toHaveText([...expected, /กลับมาแล้ว/]);
    await owner.close();
    await friend.close();
  });
});
