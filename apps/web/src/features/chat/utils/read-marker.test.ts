// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import { clearTabDrafts } from "@/lib/tab-drafts";
import {
  forgetReadMarkersInMemory,
  loadReadMarker,
  readMarkerKey,
  saveReadMarker,
} from "./read-marker";

afterEach(() => {
  localStorage.clear();
  vi.restoreAllMocks();
  forgetReadMarkersInMemory();
});

describe("chat read marker (US-10.1 AC12, C #65)", () => {
  it("is kept per user and club on this device, and only moves up", () => {
    expect(readMarkerKey("u1", "c")).toBe("thc:chat-read:u1:c");
    expect(loadReadMarker("u1", "c")).toBeNull();
    saveReadMarker("u1", "c", 42);
    expect(loadReadMarker("u1", "c")).toBe(42);
    expect(localStorage.getItem("thc:chat-read:u1:c")).toBe("42");
    saveReadMarker("u1", "c", 40);
    expect(loadReadMarker("u1", "c")).toBe(42);
    // Another member on this browser, or another club, has its own.
    expect(loadReadMarker("u2", "c")).toBeNull();
    expect(loadReadMarker("u1", "d")).toBeNull();
  });

  it("survives logging out (the logout clears the tab's drafts, not this)", () => {
    saveReadMarker("u1", "c", 7);
    clearTabDrafts();
    sessionStorage.clear();
    expect(loadReadMarker("u1", "c")).toBe(7);
  });

  it("ignores what is not a seq", () => {
    localStorage.setItem("thc:chat-read:u1:c", "abc");
    expect(loadReadMarker("u1", "c")).toBeNull();
  });

  it("falls back to memory when storage is blocked (private mode, quota)", () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("SecurityError");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("QuotaExceededError");
    });
    expect(loadReadMarker("u9", "c")).toBeNull();
    saveReadMarker("u9", "c", 5);
    expect(loadReadMarker("u9", "c")).toBe(5);
  });

  it("keeps what could not be written when only writing is blocked (quota), for the next load", () => {
    localStorage.setItem("thc:chat-read:u8:c", "3");
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("QuotaExceededError");
    });
    expect(saveReadMarker("u8", "c", 9)).toBe(9);
    // Reading still works and says 3: the newer one in memory wins.
    expect(loadReadMarker("u8", "c")).toBe(9);
    vi.restoreAllMocks();
    // Stored later by another tab past it: that one wins.
    localStorage.setItem("thc:chat-read:u8:c", "12");
    expect(loadReadMarker("u8", "c")).toBe(12);
  });
});
