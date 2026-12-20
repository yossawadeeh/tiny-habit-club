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

describe("cn with the custom text sizes (task 045)", () => {
  it("keeps text-note and a text colour together, in either order", () => {
    expect(cn("text-note", "text-muted")).toBe("text-note text-muted");
    expect(cn("text-muted", "text-note")).toBe("text-muted text-note");
  });

  it("keeps text-fine and a text colour together, in either order", () => {
    expect(cn("text-fine", "text-ink")).toBe("text-fine text-ink");
    expect(cn("text-ink", "text-fine")).toBe("text-ink text-fine");
    expect(cn("text-fine", "text-success-ink")).toBe("text-fine text-success-ink");
  });

  it("treats them as font sizes that a later size replaces", () => {
    expect(cn("text-note", "text-sm")).toBe("text-sm");
    expect(cn("text-xs", "text-note")).toBe("text-note");
    expect(cn("text-fine", "text-note")).toBe("text-note");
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

describe("cn with the custom animations (task 047)", () => {
  it("treats them as one property that a later animation replaces", () => {
    expect(cn("animate-pop", "animate-fade-in")).toBe("animate-fade-in");
    expect(cn("animate-sheet-in", "animate-fade")).toBe("animate-fade");
    expect(cn("animate-blink", "animate-spin")).toBe("animate-spin");
  });

  it("keeps an animation for another breakpoint or variant", () => {
    expect(cn("animate-sheet-in", "md:animate-dialog-in")).toBe(
      "animate-sheet-in md:animate-dialog-in",
    );
    expect(cn("animate-menu-in", "motion-reduce:animate-fade")).toBe(
      "animate-menu-in motion-reduce:animate-fade",
    );
  });
});

describe("cn with the landing animations (task 060)", () => {
  it("treats each as one animation that a later one replaces", () => {
    expect(cn("animate-bloom", "animate-sway")).toBe("animate-sway");
    expect(cn("animate-card", "animate-reveal")).toBe("animate-reveal");
    expect(cn("animate-cta-ring", "animate-twinkle")).toBe("animate-twinkle");
    expect(cn("animate-float", "animate-flicker")).toBe("animate-flicker");
    expect(cn("animate-grow-x", "animate-spin")).toBe("animate-spin");
  });

  it("keeps a motion-reduce override apart", () => {
    expect(cn("animate-bloom", "motion-reduce:animate-none")).toBe(
      "animate-bloom motion-reduce:animate-none",
    );
  });
});

describe("cn with the enter animation (task 064)", () => {
  it("treats it as one animation that a later one replaces", () => {
    expect(cn("animate-enter", "animate-pop")).toBe("animate-pop");
    expect(cn("animate-card", "animate-enter")).toBe("animate-enter");
    expect(cn("animate-enter", "motion-reduce:animate-none")).toBe(
      "animate-enter motion-reduce:animate-none",
    );
  });
});

describe("cn with the club emoji bob (task 070)", () => {
  it("treats it as one animation that a later one replaces", () => {
    expect(cn("animate-bob", "animate-pop")).toBe("animate-pop");
    expect(cn("animate-float", "animate-bob")).toBe("animate-bob");
    expect(cn("animate-bob", "motion-reduce:animate-none")).toBe(
      "animate-bob motion-reduce:animate-none",
    );
  });
});
