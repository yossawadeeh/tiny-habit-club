import {
  expect,
  type APIRequestContext,
  type Browser,
  type BrowserContext,
} from "@playwright/test";
import { clearE2ERateLimits } from "./db";

export interface Account {
  email: string;
  password: string;
  displayName: string;
}

/** Fixed E2E accounts: registered on first use, then logged in. */
export const ACCOUNTS = {
  owner: {
    email: "e2e-owner@tiny-habit.test",
    password: "e2e-password-1",
    displayName: "มายด์ E2E",
  },
  friend: {
    email: "e2e-friend@tiny-habit.test",
    password: "e2e-password-1",
    displayName: "บอส E2E",
  },
  member: {
    email: "e2e-member@tiny-habit.test",
    password: "e2e-password-1",
    displayName: "จูน E2E",
  },
} satisfies Record<string, Account>;

/** Every club the E2E creates has this name (or starts with it), so leftovers can be found and deleted. */
export const E2E_CLUB_NAME = "E2E วิ่งเช้า";

export interface E2EClub {
  id: string;
  inviteToken: string;
}

interface Envelope<T> {
  data: { item: T; items: T };
}

/** A browser context signed in as account (the session cookie is shared with its pages). */
export async function signedInContext(browser: Browser, account: Account): Promise<BrowserContext> {
  const context = await browser.newContext();
  await signIn(context.request, account);
  return context;
}

async function signIn(request: APIRequestContext, account: Account): Promise<void> {
  const login = await request.post("/api/auth/login", {
    data: { email: account.email, password: account.password },
  });
  if (login.ok()) return;
  const register = await request.post("/api/auth/register", {
    data: {
      email: account.email,
      password: account.password,
      passwordConfirm: account.password,
      displayName: account.displayName,
    },
  });
  expect(register.ok(), await register.text()).toBe(true);
}

/** Deletes the owner's clubs left by an earlier run, then creates a daily club. */
export async function createClub(owner: APIRequestContext): Promise<E2EClub> {
  await deleteE2EClubs(owner);
  // The accounts are fixed: without this, repeated runs hit CLUB_CREATE_LIMIT.
  clearE2ERateLimits();
  const res = await owner.post("/api/clubs", {
    data: { name: E2E_CLUB_NAME, emoji: "🏃", goalType: "daily", goalTarget: 1 },
  });
  expect(res.ok(), await res.text()).toBe(true);
  return ((await res.json()) as Envelope<E2EClub>).data.item;
}

export async function joinClub(member: APIRequestContext, club: E2EClub): Promise<void> {
  const res = await member.post(`/api/invites/${club.inviteToken}/join`);
  expect(res.ok(), await res.text()).toBe(true);
}

/** Checks in today (with an optional message) and returns the check-in's id. */
export async function checkIn(
  member: APIRequestContext,
  club: E2EClub,
  message = "",
): Promise<string> {
  const res = await member.post(`/api/clubs/${club.id}/check-ins`, { data: { message } });
  expect(res.ok(), await res.text()).toBe(true);
  return ((await res.json()) as Envelope<{ id: string }>).data.item.id;
}

export async function editCheckIn(
  member: APIRequestContext,
  club: E2EClub,
  checkInId: string,
  message: string,
): Promise<void> {
  const res = await member.patch(`/api/clubs/${club.id}/check-ins/${checkInId}`, {
    data: { message },
  });
  expect(res.ok(), await res.text()).toBe(true);
}

export async function cancelCheckIn(
  member: APIRequestContext,
  club: E2EClub,
  checkInId: string,
): Promise<void> {
  const res = await member.delete(`/api/clubs/${club.id}/check-ins/${checkInId}`);
  expect(res.ok(), await res.text()).toBe(true);
}

/** Deletes every club of the signed-in owner that the E2E created. */
export async function deleteE2EClubs(owner: APIRequestContext): Promise<void> {
  const res = await owner.get("/api/clubs");
  expect(res.ok(), await res.text()).toBe(true);
  const clubs = ((await res.json()) as Envelope<{ id: string; name: string; role: string }[]>).data
    .items;
  // Also a club a test renamed ("E2E วิ่งเช้า เย็น"), so none is left behind.
  for (const c of clubs.filter((x) => x.name.startsWith(E2E_CLUB_NAME) && x.role === "owner")) {
    const del = await owner.delete(`/api/clubs/${c.id}`, { data: { name: c.name } });
    expect(del.ok(), await del.text()).toBe(true);
  }
}

/** The owner edits the club's name, description and emoji. */
export async function editClub(
  owner: APIRequestContext,
  club: E2EClub,
  info: { name: string; description?: string; emoji: string },
): Promise<void> {
  const res = await owner.patch(`/api/clubs/${club.id}`, {
    data: { description: "", ...info },
  });
  expect(res.ok(), await res.text()).toBe(true);
}

/** The owner sets the goal from the next period. */
export async function changeGoal(
  owner: APIRequestContext,
  club: E2EClub,
  goalType: "daily" | "weekly" | "monthly",
  goalTarget: number,
): Promise<void> {
  const res = await owner.put(`/api/clubs/${club.id}/goal`, { data: { goalType, goalTarget } });
  expect(res.ok(), await res.text()).toBe(true);
}

export async function leaveClub(member: APIRequestContext, club: E2EClub): Promise<void> {
  const res = await member.post(`/api/clubs/${club.id}/leave`);
  expect(res.ok(), await res.text()).toBe(true);
}
