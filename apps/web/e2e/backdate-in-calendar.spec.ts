import { expect, test } from "@playwright/test";
import { ageClubByDays } from "./db";
import { ACCOUNTS, createClub, deleteE2EClubs, signedInContext } from "./helpers";

// Check-in ย้อนหลัง lives in my calendar (task 063, [C #63], US-6.2): no bar on
// the club page; tapping yesterday's day opens its box with the button.

/** A date as YYYY-MM-DD in Bangkok (BR-T), `offset` days from today. */
function bangkokDay(offset: number): string {
  const ms = Date.now() + offset * 86_400_000;
  return new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Bangkok" }).format(ms);
}

for (const viewport of [
  { name: "desktop", width: 1280, height: 900 },
  { name: "phone", width: 390, height: 844 },
]) {
  test.describe(`backdate from the calendar (${viewport.name})`, () => {
    test("tap yesterday, check in backdated and see the day filled", async ({ browser }) => {
      const owner = await signedInContext(browser, ACCOUNTS.owner);
      const club = await createClub(owner.request);
      ageClubByDays(club.id);
      const page = await owner.newPage();
      await page.setViewportSize({ width: viewport.width, height: viewport.height });
      await page.goto(`/clubs/${club.id}`);

      // No always-on bar, whatever the state of yesterday.
      await expect(page.getByTestId("today-checked-in-count")).toBeVisible();
      await expect(page.getByText(/ย้อนหลังได้ถึงเที่ยงคืนนี้/u)).toHaveCount(0);
      await expect(page.getByRole("button", { name: /Check-in ย้อนหลัง/u })).toHaveCount(0);

      // Yesterday may be in last month on the 1st.
      const yesterday = page.locator(`button[data-date="${bangkokDay(-1)}"]`);
      if ((await yesterday.count()) === 0)
        await page.getByRole("button", { name: "เดือนก่อน" }).click();
      await expect(yesterday).toHaveAttribute("aria-label", /ไม่ได้ทำ$/u);
      await yesterday.click();
      await page.getByRole("button", { name: "✓ Check-in ย้อนหลัง" }).click();

      const sheet = page.getByRole("dialog", { name: "Check-in ย้อนหลัง" });
      await sheet.getByRole("textbox").fill("ลืมกดเมื่อวาน");
      await sheet.getByRole("button", { name: "✓ Check-in" }).click();

      await expect(page.getByText("Check-in ย้อนหลังสำเร็จ")).toBeVisible();
      await expect(yesterday).toHaveAttribute("aria-label", /Check-in ย้อนหลัง$/u);
      // The offer is gone, and the popup shows what was said and can cancel it.
      await yesterday.click();
      const popup = page.getByRole("dialog");
      await expect(popup).toContainText("ลืมกดเมื่อวาน");
      await expect(popup.getByRole("button", { name: "ยกเลิก Check-in" })).toBeVisible();
      await expect(page.getByRole("button", { name: "✓ Check-in ย้อนหลัง" })).toHaveCount(0);

      await deleteE2EClubs(owner.request);
    });
  });
}
