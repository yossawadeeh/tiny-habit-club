// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { TodayGreeting } from "./today-greeting";

afterEach(cleanup);

describe("TodayGreeting", () => {
  it("greets with the server's date, not the device clock", () => {
    render(<TodayGreeting today="2026-11-25" name="มายด์" />);
    expect(screen.getByText("พ. 25 พ.ย. 2569")).toBeTruthy();
    expect(screen.getByRole("heading", { name: "สวัสดีวันพุธ มายด์ 👋" })).toBeTruthy();
  });

  it("greets without a weekday until the server's date arrives", () => {
    render(<TodayGreeting today={undefined} name="มายด์" />);
    expect(screen.getByRole("heading", { name: "สวัสดี มายด์ 👋" })).toBeTruthy();
  });
});
