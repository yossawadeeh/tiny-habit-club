import { expect, test } from "@playwright/test";
import {
  ACCOUNTS,
  checkIn,
  createClub,
  deleteE2EClubs,
  joinClub,
  signedInContext,
} from "./helpers";

// A member with the club page open sees friends' check-ins without refreshing,
// within 2 seconds, through the club's SSE stream (US-6.1 AC4, US-9.1 AC3, US-7.1 AC4).
test.describe("live check-in", () => {
  test("a member sees friends' check-ins on the today card within 2 seconds", async ({
    browser,
  }) => {
    const owner = await signedInContext(browser, ACCOUNTS.owner);
    const friend = await signedInContext(browser, ACCOUNTS.friend);
    const member = await signedInContext(browser, ACCOUNTS.member);
    const club = await createClub(owner.request);
    await joinClub(friend.request, club);
    await joinClub(member.request, club);
    const page = await friend.newPage();
    const streamOpen = page.waitForResponse((r) => r.url().endsWith(`/clubs/${club.id}/stream`));
    await page.goto(`/clubs/${club.id}`);
    await streamOpen;
    await expect(page.getByTestId("today-checked-in-count")).toContainText("0/3");

    await checkIn(owner.request, club);
    await expect(page.getByTestId("today-checked-in-count")).toContainText("1/3", {
      timeout: 2000,
    });

    // The first update may also come from the refetch made when the stream
    // opens; by now the page has settled and only a stream event refetches it.
    await checkIn(member.request, club);
    await expect(page.getByTestId("today-checked-in-count")).toContainText("2/3", {
      timeout: 2000,
    });
    await deleteE2EClubs(owner.request);
  });
});
