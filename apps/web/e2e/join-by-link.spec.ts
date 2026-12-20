import { expect, test } from "@playwright/test";
import { ACCOUNTS, createClub, deleteE2EClubs, E2E_CLUB_NAME, signedInContext } from "./helpers";

// US-4.3 AC9 (task 062): a signed-in user with no club link in the address bar
// opens the account menu, pastes the invite link and joins.
test.describe("join a club by pasting its link (US-4.3 AC9)", () => {
  test("menu → paste the full link → join page → joined", async ({ browser }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const club = await createClub(owner.request);
    const page = await friend.newPage();
    await page.goto("/home");
    const origin = new URL(page.url()).origin;

    await page.getByRole("button", { name: "เมนูบัญชี" }).click();
    await page.getByRole("menuitem", { name: "🔗 เข้าร่วม Club" }).click();
    await expect(page).toHaveURL(/\/account\/join$/);
    await expect(page.getByRole("heading", { name: "🔗 เข้าร่วม Club" })).toBeVisible();

    // The link as a friend would send it, with spaces and a new line around it.
    await page.getByLabel("ลิงก์เชิญ").fill(`  ${origin}/join/${club.inviteToken}/\n`);
    await page.getByRole("button", { name: "ดูก่อนเข้าร่วม" }).click();
    await expect(page).toHaveURL(new RegExp(`/join/${club.inviteToken}$`));
    await expect(page.getByRole("heading", { name: new RegExp(E2E_CLUB_NAME) })).toBeVisible();

    await page.getByRole("button", { name: "เข้าร่วม", exact: true }).click();
    await expect(page).toHaveURL(new RegExp(`/clubs/${club.id}$`));
    await expect(page.getByRole("heading", { name: "☀️ วันนี้ของ Club" })).toBeVisible();

    await deleteE2EClubs(owner.request);
  });

  test("a bare token and Enter also work", async ({ browser }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const club = await createClub(owner.request);
    const page = await friend.newPage();
    await page.goto("/account/join");
    await page.getByLabel("ลิงก์เชิญ").fill(club.inviteToken);
    await page.getByLabel("ลิงก์เชิญ").press("Enter");
    await expect(page).toHaveURL(new RegExp(`/join/${club.inviteToken}$`));
    await expect(page.getByRole("heading", { name: new RegExp(E2E_CLUB_NAME) })).toBeVisible();

    await deleteE2EClubs(owner.request);
  });

  test("a link that is not an invite shows the error and stays", async ({ browser }) => {
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const page = await friend.newPage();
    await page.goto("/account/join");

    for (const text of ["", "สวัสดี ชวนมาเข้า Club", "javascript:alert(1)", "https://example.org/"]) {
      await page.getByLabel("ลิงก์เชิญ").fill(text);
      await page.getByRole("button", { name: "ดูก่อนเข้าร่วม" }).click();
      await expect(page.getByRole("alert")).toContainText("ลิงก์ไม่ถูกต้อง ลองคัดลอกลิงก์จากเพื่อนอีกครั้ง");
      await expect(page).toHaveURL(/\/account\/join$/);
    }
  });

  test("a well-formed link that the server does not know is told so on the join page", async ({
    browser,
  }) => {
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const page = await friend.newPage();
    await page.goto("/account/join");
    const origin = new URL(page.url()).origin;
    await page.getByLabel("ลิงก์เชิญ").fill(`${origin}/join/Zz9Zz9Zz9Zz9Zz9Zz9Zz9Z`);
    await page.getByLabel("ลิงก์เชิญ").press("Enter");
    await expect(page).toHaveURL(/\/join\/Zz9/);
    await expect(page.getByText("ลิงก์นี้ใช้ไม่ได้")).toBeVisible();
  });
});
