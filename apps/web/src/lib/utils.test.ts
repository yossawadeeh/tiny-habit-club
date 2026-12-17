import { describe, expect, it } from "vitest";
import { buttonVariants } from "@/components/button";
import { cn } from "@/lib/utils";

const heights = (classes: string) => classes.split(" ").filter((c) => c.startsWith("min-h-"));

describe("cn", () => {
  it("treats the custom touch spacing as a height that a later height replaces", () => {
    expect(cn("min-h-touch", "min-h-12")).toBe("min-h-12");
    expect(cn("min-h-12", "min-h-touch")).toBe("min-h-touch");
  });

  it("treats the custom radius tokens as border radius that a later radius replaces (task 051)", () => {
    expect(cn("rounded-full", "rounded-card")).toBe("rounded-card");
    expect(cn("rounded-card", "rounded-full")).toBe("rounded-full");
    expect(cn("rounded-input", "rounded-panel", "rounded-frame")).toBe("rounded-frame");
    expect(cn("rounded-t-card", "rounded-t-lg")).toBe("rounded-t-lg");
  });
});

describe("buttonVariants", () => {
  it.each([
    ["sm", "min-h-touch"], // 44px
    ["md", "min-h-12"], // 48px
    ["lg", "min-h-14"], // 56px
  ] as const)("size %s has one height class: %s", (size, height) => {
    expect(heights(cn(buttonVariants({ size })))).toEqual([height]);
  });

  it.each(["sm", "md", "lg"] as const)(
    "size %s has one height class without wrapping in cn (Link className={buttonVariants(...)})",
    (size) => {
      expect(heights(buttonVariants({ size }))).toHaveLength(1);
    },
  );

  it("lets a caller's height win without !", () => {
    expect(heights(cn(buttonVariants({ size: "lg" }), "min-h-[58px]"))).toEqual(["min-h-[58px]"]);
  });
});
