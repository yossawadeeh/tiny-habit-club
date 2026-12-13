import { toApiError } from "@/service/api-error";

/**
 * The check-in shown is out of date: it was cancelled elsewhere (404) or the
 * day has moved on so it can't be cancelled any more (409). The page should
 * refresh its club data.
 */
export function isStaleCheckIn(error: unknown): boolean {
  const { status } = toApiError(error);
  return status === 404 || status === 409;
}
