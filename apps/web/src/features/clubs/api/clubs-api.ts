import { api } from "@/service/api";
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
}

export interface ClubList {
  clubs: Club[];
  maxClubs: number;
}

interface Envelope<T> {
  success: true;
  data: T;
}

export async function listClubs(): Promise<ClubList> {
  const res = await api.get<Envelope<ClubList>>("/clubs");
  return res.data.data;
}

export async function getClub(id: string): Promise<Club> {
  const res = await api.get<Envelope<Club>>(`/clubs/${encodeURIComponent(id)}`);
  return res.data.data;
}

export async function createClub(input: ClubForm): Promise<Club> {
  const res = await api.post<Envelope<Club>>("/clubs", input);
  return res.data.data;
}

export interface ClubInfoInput {
  name: string;
  description: string;
  emoji: string;
}

export async function updateClub(id: string, input: ClubInfoInput): Promise<Club> {
  const res = await api.patch<Envelope<Club>>(`/clubs/${encodeURIComponent(id)}`, input);
  return res.data.data;
}

export async function changeGoal(
  id: string,
  input: { goalType: Goal["type"]; goalTarget: number },
): Promise<Club> {
  const res = await api.put<Envelope<Club>>(`/clubs/${encodeURIComponent(id)}/goal`, input);
  return res.data.data;
}
