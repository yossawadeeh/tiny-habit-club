// @vitest-environment jsdom
import { cleanup, screen } from "@testing-library/react";
import { Route, Routes } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { api } from "@/service/api";
import { renderWithProviders } from "@/test-utils";
import { JoinPage } from "./join-page";

const original = api.defaults.adapter;

beforeEach(() => {
  // The API never answers: the session and the invite stay loading.
  api.defaults.adapter = () => new Promise(() => undefined);
});

afterEach(() => {
  cleanup();
  api.defaults.adapter = original;
});

describe("join page while the session loads", () => {
  it("shows a skeleton, not a blank page (PRD 6.2)", () => {
    renderWithProviders(
      <Routes>
        <Route path="/join/:token" element={<JoinPage />} />
      </Routes>,
      { path: "/join/tok123" },
    );
    expect(screen.getByLabelText("กำลังโหลด").getAttribute("aria-busy")).toBe("true");
  });
});
