import { api } from "@/service/api";
import type { LoginForm, RegisterForm } from "../utils/auth-schemas";

export interface CurrentUser {
  id: string;
  email: string;
  displayName: string;
  avatarUrl: string | null;
}

interface Envelope<T> {
  success: true;
  data: T;
}

export async function fetchMe(): Promise<CurrentUser> {
  const res = await api.get<Envelope<CurrentUser>>("/auth/me");
  return res.data.data;
}

export async function login(input: LoginForm): Promise<CurrentUser> {
  const res = await api.post<Envelope<CurrentUser>>("/auth/login", input);
  return res.data.data;
}

export async function register(input: RegisterForm): Promise<CurrentUser> {
  const res = await api.post<Envelope<CurrentUser>>("/auth/register", input);
  return res.data.data;
}
