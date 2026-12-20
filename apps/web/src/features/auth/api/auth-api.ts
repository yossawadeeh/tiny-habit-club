import { IMAGE_UPLOAD_TIMEOUT_MS } from "@/lib/image-upload";
import { api } from "@/service/api";
import type { ItemEnvelope } from "@/service/envelope";
import type { ChangePasswordForm, LoginForm, RegisterForm } from "../utils/auth-schemas";

export interface CurrentUser {
  id: string;
  email: string;
  displayName: string;
  avatarUrl: string | null;
  /**
   * Logged in with an admin's temporary password: must set a new one before
   * anything else (US-12.1 AC4). The API refuses other calls until then.
   */
  mustChangePassword?: boolean;
}

export async function fetchMe(): Promise<CurrentUser> {
  const res = await api.get<ItemEnvelope<CurrentUser>>("/auth/me");
  return res.data.data.item;
}

export async function login(input: LoginForm): Promise<CurrentUser> {
  const res = await api.post<ItemEnvelope<CurrentUser>>("/auth/login", input);
  return res.data.data.item;
}

export async function register(input: RegisterForm): Promise<CurrentUser> {
  const res = await api.post<ItemEnvelope<CurrentUser>>("/auth/register", input);
  return res.data.data.item;
}

/** Revokes this device's session and clears the auth cookies (US-1.2 AC4). */
export async function logout(): Promise<void> {
  await api.post("/auth/logout");
}

/** Changes the password; other devices are signed out (US-1.3). */
export async function changePassword(input: ChangePasswordForm): Promise<void> {
  await api.put("/auth/password", input);
}

export async function updateProfile(input: { displayName: string }): Promise<CurrentUser> {
  const res = await api.patch<ItemEnvelope<CurrentUser>>("/profile", input);
  return res.data.data.item;
}

export async function uploadAvatar(file: File): Promise<CurrentUser> {
  const form = new FormData();
  form.append("file", file);
  const res = await api.put<ItemEnvelope<CurrentUser>>("/profile/avatar", form, {
    timeout: IMAGE_UPLOAD_TIMEOUT_MS,
  });
  return res.data.data.item;
}

export async function removeAvatar(): Promise<CurrentUser> {
  const res = await api.delete<ItemEnvelope<CurrentUser>>("/profile/avatar");
  return res.data.data.item;
}
