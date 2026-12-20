import { expect, test, type BrowserContext } from "@playwright/test";
import { ACCOUNTS, signedInContext } from "./helpers";

// Create-club preview (task 073, [C #73]): the box is the real Home card with sample progress.
// What only a real browser shows: it follows what is typed, nothing in it can be focused or
// clicked, and the page keeps the form on the left and the preview on the right (stacked on a phone).

let owner: BrowserContext;

test.beforeAll(async ({ browser }) => {
  owner = await signedInContext(browser, ACCOUNTS.owner);
});

test.afterAll(async () => {
  await owner.close();
});

for (const width of [1280, 390]) {
  test(`preview card shows the typed name and goal at ${String(width)}px`, async () => {
    const page = await owner.newPage();
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/clubs/new");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await page.evaluate(() => document.fonts.ready);

    await page.getByLabel("Habit ที่จะทำ (ชื่อ Club)").fill("อ่านหนังสือ 20 หน้า");
    await page.getByRole("radio", { name: "🗓️ ต่อเดือน" }).click();
    await page.getByRole("radio", { name: "อ่านหนังสือ" }).click();

    const preview = page.getByRole("complementary", { name: "ตัวอย่างการ์ด" });
    const card = preview.locator("section");
    await expect(card).toContainText("📚");
    await expect(card).toContainText("อ่านหนังสือ 20 หน้า");
    await expect(card).toContainText("🎯 อย่างน้อย");
    await expect(card).toContainText("/เดือน");
    await expect(card).toContainText("เดือนนี้ของฉัน");
    await expect(card).toContainText("วันนี้ยังไม่ทำ");
    await expect(card).toContainText("🔥 Streak 0 เดือน");
    await expect(card).toContainText("👥 วันนี้ทำแล้ว 0/1 คน");

    // Nothing in the sample can be clicked or reached with the keyboard.
    await expect(preview.locator("a, button")).toHaveCount(0);
    await expect(preview.locator("[inert]")).toHaveCount(1);
    const url = page.url();
    await card.getByText("ดู Club").click({ force: true });
    expect(page.url()).toBe(url);

    // Layout: form on the left, preview on the right; a phone stacks them.
    const form = await page.locator("form").boundingBox();
    const aside = await preview.boundingBox();
    if (!form || !aside) throw new Error("form or preview not rendered");
    if (width >= 1024) {
      expect(aside.x).toBeGreaterThan(form.x + form.width - 1);
    } else {
      expect(aside.y).toBeGreaterThan(form.y + form.height - 1);
    }
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    ).toBe(true);

    if (process.env.PREVIEW_SHOTS) {
      await page.screenshot({
        path: `../../docs/product/preview-073/w${String(width)}.png`,
        fullPage: true,
      });
    }
    await page.close();
  });
}
