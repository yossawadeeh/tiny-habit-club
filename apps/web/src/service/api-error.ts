import axios, { AxiosError, AxiosHeaders } from "axios";

/** Error envelope returned by the API (go-banana engine/base, ADR 0003). */
interface ApiErrorBody {
  apiVersion?: string;
  error?: { code: string; message: string };
}

export interface ApiError {
  status: number | null;
  code: string;
  message: string;
}

const FALLBACK_MESSAGE = "เกิดข้อผิดพลาด กรุณาลองใหม่อีกครั้ง";
const NETWORK_MESSAGE = "เชื่อมต่อไม่ได้ ตรวจสอบอินเทอร์เน็ตแล้วลองใหม่";

/** Turns any thrown value into the API's code + Thai message. */
export function toApiError(err: unknown): ApiError {
  if (axios.isAxiosError<ApiErrorBody>(err)) {
    const body = err.response?.data;
    if (body?.error) {
      return {
        status: err.response?.status ?? null,
        code: body.error.code,
        message: body.error.message,
      };
    }
    if (!err.response) {
      return { status: null, code: "NETWORK", message: NETWORK_MESSAGE };
    }
    return { status: err.response.status, code: "UNKNOWN", message: FALLBACK_MESSAGE };
  }
  return { status: null, code: "UNKNOWN", message: FALLBACK_MESSAGE };
}

/** True when the request failed because the caller is not signed in. */
export function isUnauthorizedError(err: unknown): boolean {
  return axios.isAxiosError(err) && err.response?.status === 401;
}

/** Builds an API error as axios would throw it. For tests. */
export function makeApiError(status: number, code: string, message: string): AxiosError {
  const config = { headers: new AxiosHeaders() };
  return new AxiosError("Request failed", "ERR_BAD_RESPONSE", config, null, {
    status,
    statusText: "",
    headers: {},
    config,
    data: { apiVersion: "1.0.0", error: { code, message } },
  });
}

/** Only same-app paths are allowed as a post-login redirect (no open redirect). */
export function safeNextPath(next: string | null | undefined, fallback = "/home"): string {
  if (!next?.startsWith("/") || next.startsWith("//") || next.startsWith("/\\")) return fallback;
  return next;
}
