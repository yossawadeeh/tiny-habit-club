// @vitest-environment jsdom
import { cleanup, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { renderWithProviders } from "@/test-utils";
import { NotFoundPage } from "./not-found-page";

afterEach(cleanup);

describe("not found page", () => {
  it("says the page is missing in Thai and leads back Home", () => {
    renderWithProviders(<NotFoundPage />, { path: "/nope" });
    expect(screen.getByRole("heading", { name: "ไม่พบหน้านี้" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "กลับหน้าแรก" }).getAttribute("href")).toBe("/home");
  });
});
