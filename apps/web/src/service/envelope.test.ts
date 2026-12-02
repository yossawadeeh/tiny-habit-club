import { afterEach, describe, expect, it, vi } from "vitest";
import { fetchMe } from "@/features/auth/api/auth-api";
import { listClubs } from "@/features/clubs/api/clubs-api";

const { getMock } = vi.hoisted(() => ({ getMock: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get: getMock } }));

afterEach(() => {
  vi.resetAllMocks();
});

describe("API envelope (go-banana)", () => {
  it("reads a single item from data.item", async () => {
    const me = { id: "u1", email: "a@x.com", displayName: "มายด์", avatarUrl: null };
    getMock.mockResolvedValue({ data: { apiVersion: "1.0.0", data: { item: me } } });
    await expect(fetchMe()).resolves.toEqual(me);
  });

  it("reads a list from data.items and adds the club limit", async () => {
    getMock.mockResolvedValue({ data: { apiVersion: "1.0.0", data: { items: [{ id: "c1" }] } } });
    await expect(listClubs()).resolves.toEqual({ clubs: [{ id: "c1" }], maxClubs: 20 });
  });
});
