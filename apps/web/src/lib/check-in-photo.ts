import { api } from "@/service/api";

/**
 * The photo route checks membership on every request and redirects to a URL
 * that expires a minute later (US-6.1 AC1.6, E20), so it is safe to use as <img src>.
 * Shared: the check-in control and the club's today card both show photos.
 */
export function checkInPhotoUrl(clubId: string, checkInId: string): string {
  return `${api.defaults.baseURL ?? ""}/clubs/${encodeURIComponent(clubId)}/check-ins/${encodeURIComponent(checkInId)}/photo`;
}
