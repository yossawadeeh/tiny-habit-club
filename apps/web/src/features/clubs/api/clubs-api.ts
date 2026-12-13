import { api } from "@/service/api";
import type { ItemEnvelope, ItemsEnvelope } from "@/service/envelope";
import type { CheckIn } from "@/types/check-in";
import type { PeriodProgress } from "@/types/progress";
import type { ClubForm } from "../utils/club-schema";
import type { Goal } from "../utils/goal";

export interface Club {
  id: string;
  name: string;
  description: string | null;
  emoji: string;
  role: "owner" | "member";
  memberCount: number;
  maxMembers: number;
  startDate: string;
  goal: Goal;
  pendingGoal: Goal | null;
  /** Every member can copy the invite link (US-4.1 AC2). */
  inviteToken: string;
  /** The server's today, "YYYY-MM-DD" (BR-T). */
  today: string;
  /** My check-in on today, if any (F6). */
  myCheckIn: CheckIn | null;
  /** Only in the Home list (US-3.3 AC1): my progress this period, streak and badge. */
  myProgress?: PeriodProgress;
  /** Only in the Home list: members who checked in today. */
  checkedInCount?: number;
}

export interface ClubList {
  clubs: Club[];
  maxClubs: number;
}

/** A user can be in at most 20 clubs (BR-M3). */
export const MAX_CLUBS = 20;

export async function listClubs(): Promise<ClubList> {
  const res = await api.get<ItemsEnvelope<Club>>("/clubs");
  return { clubs: res.data.data.items, maxClubs: MAX_CLUBS };
}

export async function getClub(id: string): Promise<Club> {
  const res = await api.get<ItemEnvelope<Club>>(`/clubs/${encodeURIComponent(id)}`);
  return res.data.data.item;
}

export async function createClub(input: ClubForm): Promise<Club> {
  const res = await api.post<ItemEnvelope<Club>>("/clubs", input);
  return res.data.data.item;
}

export interface ClubInfoInput {
  name: string;
  description: string;
  emoji: string;
}

export async function updateClub(id: string, input: ClubInfoInput): Promise<Club> {
  const res = await api.patch<ItemEnvelope<Club>>(`/clubs/${encodeURIComponent(id)}`, input);
  return res.data.data.item;
}

export async function changeGoal(
  id: string,
  input: { goalType: Goal["type"]; goalTarget: number },
): Promise<Club> {
  const res = await api.put<ItemEnvelope<Club>>(`/clubs/${encodeURIComponent(id)}/goal`, input);
  return res.data.data.item;
}

export interface InvitePreview {
  name: string;
  emoji: string;
  goal: Goal;
  memberCount: number;
  maxMembers: number;
  isFull: boolean;
  isMember: boolean;
  clubId: string | null;
}

export async function previewInvite(token: string): Promise<InvitePreview> {
  const res = await api.get<ItemEnvelope<InvitePreview>>(`/invites/${encodeURIComponent(token)}`);
  return res.data.data.item;
}

export async function joinClub(token: string): Promise<Club> {
  const res = await api.post<ItemEnvelope<Club>>(`/invites/${encodeURIComponent(token)}/join`);
  return res.data.data.item;
}

export async function resetInvite(id: string): Promise<Club> {
  const res = await api.post<ItemEnvelope<Club>>(`/clubs/${encodeURIComponent(id)}/invite/reset`);
  return res.data.data.item;
}

/** Leaves the club at once (US-5.1). The owner gets CLUB_OWNER_CANNOT_LEAVE (BR-M4). */
export async function leaveClub(id: string): Promise<void> {
  await api.post(`/clubs/${encodeURIComponent(id)}/leave`);
}

/** An active member as the settings list shows them (US-5.2). */
export interface Member {
  /** The member's public user id. */
  id: string;
  displayName: string;
  avatarUrl: string | null;
  role: "owner" | "member";
  /** Day of the latest join, "YYYY-MM-DD" in the server timezone (BR-T). */
  joinedOn: string;
  isMe: boolean;
}

/** Active members, owner first then by latest join. */
export async function listMembers(id: string): Promise<Member[]> {
  const res = await api.get<ItemsEnvelope<Member>>(`/clubs/${encodeURIComponent(id)}/members`);
  return res.data.data.items;
}

/** Owner removes a member; resetInvite also issues a new link (US-5.2 AC4). */
export async function removeMember(
  id: string,
  memberId: string,
  resetInvite: boolean,
): Promise<Club> {
  const res = await api.delete<ItemEnvelope<Club>>(
    `/clubs/${encodeURIComponent(id)}/members/${encodeURIComponent(memberId)}`,
    { params: { resetInvite } },
  );
  return res.data.data.item;
}

/**
 * Deletes the club for good (US-5.3). The server checks the typed name again
 * after trimming both ends ([C #39]); only the owner may delete.
 */
export async function deleteClub(id: string, name: string): Promise<void> {
  await api.delete(`/clubs/${encodeURIComponent(id)}`, { data: { name } });
}
