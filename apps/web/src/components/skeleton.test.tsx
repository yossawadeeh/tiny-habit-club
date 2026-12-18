// @vitest-environment jsdom
import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Skeleton } from "./skeleton";

afterEach(cleanup);

describe("Skeleton", () => {
  it("is hidden from assistive tech: the region around it says it is loading", () => {
    const { container } = render(<Skeleton className="h-4" />);
    expect(container.firstElementChild?.getAttribute("aria-hidden")).toBe("true");
  });

  it("stops pulsing when the user asks for less motion (PRD 7.1)", () => {
    const { container } = render(<Skeleton />);
    expect(container.firstElementChild?.className).toContain("motion-reduce:animate-none");
  });
});
