import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { createPortal } from "react-dom";
import { useReducedMotion } from "@/hooks/use-reduced-motion";
import { cn } from "@/lib/utils";

export const TOAST_DURATION_MS = 3000;
/** The last stretch of the 3 seconds is the fade out (PRD 7.1 M7). */
export const TOAST_EXIT_MS = 200;

type ToastTone = "success" | "error";

interface ToastItem {
  id: number;
  message: string;
  tone: ToastTone;
  leaving: boolean;
}

interface ToastApi {
  show: (message: string, tone?: ToastTone) => void;
}

const ToastContext = createContext<ToastApi | null>(null);

/** Short feedback after an action, auto-hides after ~3s (PRD 6.2 Toast). */
export function ToastProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<ToastItem[]>([]);
  const nextId = useRef(0);
  const reduced = useReducedMotion();
  const timers = useRef(new Set<number>());

  useEffect(() => {
    const all = timers.current;
    return () => {
      for (const t of all) window.clearTimeout(t);
      all.clear();
    };
  }, []);

  const show = useCallback((message: string, tone: ToastTone = "success") => {
    nextId.current += 1;
    const id = nextId.current;
    setItems((prev) => [...prev, { id, message, tone, leaving: false }]);
    const later = (fn: () => void, ms: number) => {
      const t = window.setTimeout(() => {
        timers.current.delete(t);
        fn();
      }, ms);
      timers.current.add(t);
    };
    later(() => {
      setItems((prev) => prev.map((t) => (t.id === id ? { ...t, leaving: true } : t)));
    }, TOAST_DURATION_MS - TOAST_EXIT_MS);
    later(() => {
      setItems((prev) => prev.filter((t) => t.id !== id));
    }, TOAST_DURATION_MS);
  }, []);

  const api = useMemo(() => ({ show }), [show]);

  return (
    <ToastContext.Provider value={api}>
      {children}
      {/* Portalled to <body> so an open Dialog (which makes other body children inert) leaves it readable. */}
      {createPortal(
        <div
          aria-live="polite"
          data-toast-region
          className="pointer-events-none fixed inset-x-0 bottom-24 z-[70] flex flex-col items-center gap-2 px-4 md:bottom-8"
        >
          {items.map((t) => (
            <div
              key={t.id}
              role={t.tone === "error" ? "alert" : "status"}
              className={cn(
                "rounded-full px-5 py-3 text-sm font-bold shadow-pop",
                // M7 (PRD 7.1): slides up and fades in, fades out; only fades under reduced motion.
                t.leaving ? "animate-fade-out" : reduced ? "animate-fade" : "animate-toast-in",
                t.tone === "error" ? "bg-danger-deep text-white" : "bg-ink-strong text-white",
              )}
            >
              {t.message}
            </div>
          ))}
        </div>,
        document.body,
      )}
    </ToastContext.Provider>
  );
}

export function useToast(): ToastApi {
  const ctx = useContext(ToastContext);
  if (!ctx) throw new Error("useToast must be used inside <ToastProvider>");
  return ctx;
}
