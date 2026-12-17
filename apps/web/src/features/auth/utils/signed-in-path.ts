import type { CurrentUser } from "../api/auth-api";

/** Where a user with an admin's temporary password must go first (US-12.1 AC4). */
export const SET_NEW_PASSWORD_PATH = "/account/password";

/**
 * Where a signed-in user goes from a public page (login, join): the
 * set-new-password page while a temporary password is in use, whatever
 * `next` says (US-12.1 AC4); `next` otherwise.
 */
export function signedInPath(user: CurrentUser, next: string): string {
  return user.mustChangePassword ? SET_NEW_PASSWORD_PATH : next;
}
