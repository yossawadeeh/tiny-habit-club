// @vitest-environment jsdom
import { beforeEach, describe, expect, it } from "vitest";
import { clearTabDrafts } from "./tab-drafts";

beforeEach(() => {
  sessionStorage.clear();
});

describe("clearTabDrafts", () => {
  it("removes every thc.* key of the tab and nothing else", () => {
    sessionStorage.setItem("thc.chat.unsent.u1.c1", "[]");
    sessionStorage.setItem("thc.chat.unsent.u1.c2", "[]");
    sessionStorage.setItem("other", "keep");
    clearTabDrafts();
    expect(sessionStorage.length).toBe(1);
    expect(sessionStorage.getItem("other")).toBe("keep");
  });
});
