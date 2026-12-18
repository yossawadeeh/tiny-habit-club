// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { mockReducedMotion } from "@/test-utils";
import type { ChatMessage } from "../api/chat-api";
import { OtherMessage } from "./chat-message-item";

const message: ChatMessage = {
  seq: 1,
  clientMsgId: "c1",
  body: "สวัสดี",
  sentAt: "2026-11-25T07:03:00+07:00",
  sender: { id: "u2", displayName: "ต้น", avatarUrl: null, hasLeft: false },
};

let restore: (() => void) | undefined;
afterEach(() => {
  cleanup();
  restore?.();
  restore = undefined;
});

const item = () => screen.getByText("สวัสดี").closest("li");

describe("OtherMessage motion (PRD 7.1 M6)", () => {
  it("fades in when fresh", () => {
    render(<OtherMessage message={message} fresh />);
    expect(item()?.className).toContain("animate-fade-in");
  });

  it("does not animate by default (history)", () => {
    render(<OtherMessage message={message} />);
    expect(item()?.className).not.toContain("animate-fade-in");
  });

  it("does not move under reduced motion", () => {
    restore = mockReducedMotion(true);
    render(<OtherMessage message={message} fresh />);
    expect(item()?.className).not.toContain("animate-fade-in");
  });
});
