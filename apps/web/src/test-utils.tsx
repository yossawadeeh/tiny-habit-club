import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render } from "@testing-library/react";
import { type ReactElement, type ReactNode } from "react";
import { MemoryRouter } from "react-router-dom";
import { ToastProvider } from "@/components/toast";

/** Renders UI with a fresh query client (no retries), router and toasts. */
export function renderWithProviders(ui: ReactElement, { path = "/" }: { path?: string } = {}) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  // A wrapper (not a nested element) so rerender() keeps the providers.
  function Providers({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <ToastProvider>
          <MemoryRouter initialEntries={[path]}>{children}</MemoryRouter>
        </ToastProvider>
      </QueryClientProvider>
    );
  }
  return { client, ...render(ui, { wrapper: Providers }) };
}

/** Pretends the OS asks for less motion (PRD 7.1); returns the restore function. */
export function mockReducedMotion(reduce: boolean): () => void {
  const original: unknown = Reflect.get(window, "matchMedia");
  window.matchMedia = ((query: string) => ({
    matches: reduce && query.includes("prefers-reduced-motion"),
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  })) as unknown as typeof window.matchMedia;
  return () => {
    window.matchMedia = original as typeof window.matchMedia;
  };
}

export interface IntersectionObserverMock {
  /** Observers created and not yet disconnected. */
  live: () => number;
  /** Observers created in all. */
  created: () => number;
  /** Tells the observers watching `el` that it came into (or left) view. */
  trigger: (el: Element, isIntersecting?: boolean) => void;
  restore: () => void;
}

/** jsdom has no IntersectionObserver: installs one the test can fire by hand (landing reveal, task 060). */
export function mockIntersectionObserver(): IntersectionObserverMock {
  const original: unknown = Reflect.get(window, "IntersectionObserver");
  interface Watcher {
    callback: IntersectionObserverCallback;
    targets: Set<Element>;
    open: boolean;
  }
  const watchers: Watcher[] = [];
  class FakeObserver {
    private readonly watcher: Watcher;
    constructor(callback: IntersectionObserverCallback) {
      this.watcher = { callback, targets: new Set(), open: true };
      watchers.push(this.watcher);
    }
    observe(el: Element) {
      this.watcher.targets.add(el);
    }
    unobserve(el: Element) {
      this.watcher.targets.delete(el);
    }
    disconnect() {
      this.watcher.open = false;
      this.watcher.targets.clear();
    }
    takeRecords() {
      return [];
    }
  }
  Reflect.set(window, "IntersectionObserver", FakeObserver);
  return {
    live: () => watchers.filter((w) => w.open).length,
    created: () => watchers.length,
    trigger: (el, isIntersecting = true) => {
      for (const w of watchers) {
        if (!w.open || !w.targets.has(el)) continue;
        w.callback(
          [{ target: el, isIntersecting } as IntersectionObserverEntry],
          w as unknown as IntersectionObserver,
        );
      }
    },
    restore: () => {
      if (original === undefined) Reflect.deleteProperty(window, "IntersectionObserver");
      else Reflect.set(window, "IntersectionObserver", original);
    },
  };
}
