// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useRef } from "react";
import { afterEach, describe, expect, it } from "vitest";
import { useKeyboardScroll } from "./use-keyboard-scroll";

function Shell({ scrolls = true }: { scrolls?: boolean }) {
  const main = useRef<HTMLElement>(null);
  useKeyboardScroll(main);
  return (
    <div>
      <nav aria-label="menu">
        <a href="#x">link</a>
        <button type="button">btn</button>
        <div role="menu">
          <a role="menuitem" href="#y">
            item
          </a>
        </div>
      </nav>
      <main ref={main} data-testid="main" style={{ overflowY: scrolls ? "auto" : "visible" }}>
        <input aria-label="field" />
      </main>
    </div>
  );
}

function setSizes(el: HTMLElement) {
  Object.defineProperty(el, "clientHeight", { configurable: true, value: 600 });
  Object.defineProperty(el, "scrollHeight", { configurable: true, value: 2000 });
}

afterEach(cleanup);

describe("keyboard scrolling of the app shell's content (task 069)", () => {
  it("PageDown / PageUp / End / Home scroll the content when nothing is focused", async () => {
    const user = userEvent.setup();
    render(<Shell />);
    const main = screen.getByTestId("main");
    setSizes(main);
    await user.keyboard("{PageDown}");
    expect(main.scrollTop).toBeGreaterThan(400);
    const after = main.scrollTop;
    await user.keyboard("{PageUp}");
    expect(main.scrollTop).toBeLessThan(after);
    await user.keyboard("{End}");
    expect(main.scrollTop).toBe(1400);
    await user.keyboard("{Home}");
    expect(main.scrollTop).toBe(0);
  });

  it("Space and the arrow keys scroll it too when nothing is focused", async () => {
    const user = userEvent.setup();
    render(<Shell />);
    const main = screen.getByTestId("main");
    setSizes(main);
    await user.keyboard(" ");
    expect(main.scrollTop).toBeGreaterThan(400);
    await user.keyboard("{Shift>} {/Shift}");
    expect(main.scrollTop).toBe(0);
    await user.keyboard("{ArrowDown}");
    expect(main.scrollTop).toBeGreaterThan(0);
  });

  it("PageDown scrolls it from a link in the menu (a click on a club leaves the focus there)", async () => {
    const user = userEvent.setup();
    render(<Shell />);
    const main = screen.getByTestId("main");
    setSizes(main);
    screen.getByRole("link", { name: "link" }).focus();
    await user.keyboard("{PageDown}");
    expect(main.scrollTop).toBeGreaterThan(400);
  });

  it("leaves Space and Enter to a focused link or button, and the arrows to a menu", async () => {
    const user = userEvent.setup();
    render(<Shell />);
    const main = screen.getByTestId("main");
    setSizes(main);
    screen.getByRole("button", { name: "btn" }).focus();
    await user.keyboard(" ");
    expect(main.scrollTop).toBe(0);
    screen.getByRole("menuitem").focus();
    await user.keyboard("{PageDown}{ArrowDown}");
    expect(main.scrollTop).toBe(0);
  });

  it("leaves the keys to an open dialog", async () => {
    const user = userEvent.setup();
    render(<Shell />);
    const main = screen.getByTestId("main");
    setSizes(main);
    const dialog = document.body.appendChild(document.createElement("div"));
    dialog.setAttribute("aria-modal", "true");
    await user.keyboard("{PageDown}");
    expect(main.scrollTop).toBe(0);
    dialog.remove();
  });

  it("leaves a text field alone", async () => {
    const user = userEvent.setup();
    render(<Shell />);
    const main = screen.getByTestId("main");
    setSizes(main);
    await user.click(screen.getByRole("textbox", { name: "field" }));
    await user.keyboard("{PageDown}{End} ");
    expect(main.scrollTop).toBe(0);
  });

  it("does nothing where the content is not the scroller (a phone: the window scrolls) or has nothing to scroll", async () => {
    const user = userEvent.setup();
    render(<Shell scrolls={false} />);
    const main = screen.getByTestId("main");
    setSizes(main);
    const press = new KeyboardEvent("keydown", {
      key: "PageDown",
      bubbles: true,
      cancelable: true,
    });
    document.body.dispatchEvent(press);
    expect(press.defaultPrevented).toBe(false);
    expect(main.scrollTop).toBe(0);
    cleanup();

    render(<Shell />);
    const short = screen.getByTestId("main");
    Object.defineProperty(short, "clientHeight", { configurable: true, value: 600 });
    Object.defineProperty(short, "scrollHeight", { configurable: true, value: 600 });
    await user.keyboard("{PageDown}");
    expect(short.scrollTop).toBe(0);
  });
});
