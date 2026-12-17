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
