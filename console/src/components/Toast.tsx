import { createContext, useCallback, useContext, useState } from "react";
import { CheckIcon, XIcon, InfoIcon } from "./icons";

type ToastKind = "success" | "error" | "info";
interface Toast {
  id: number;
  msg: string;
  kind: ToastKind;
}

const Ctx = createContext<{ push: (msg: string, kind: ToastKind) => void } | null>(null);

let seq = 0;

// ToastProvider renders a bottom-right stack of auto-dismissing toasts, so success
// and error feedback no longer has to live as inline banners on the page.
export function ToastProvider({ children }: { children: React.ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([]);
  const remove = (id: number) => setToasts((t) => t.filter((x) => x.id !== id));
  const push = useCallback((msg: string, kind: ToastKind) => {
    const id = ++seq;
    setToasts((t) => [...t, { id, msg, kind }]);
    setTimeout(() => remove(id), 3500);
  }, []);

  return (
    <Ctx.Provider value={{ push }}>
      {children}
      <div className="toast-stack">
        {toasts.map((t) => {
          const Ico = t.kind === "success" ? CheckIcon : t.kind === "error" ? XIcon : InfoIcon;
          return (
            <div key={t.id} className={`toast toast-${t.kind}`} onClick={() => remove(t.id)} role="status">
              <span className="toast-ico"><Ico size={16} /></span>
              <span>{t.msg}</span>
            </div>
          );
        })}
      </div>
    </Ctx.Provider>
  );
}

export function useToast() {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("useToast must be used within ToastProvider");
  return {
    success: (m: string) => ctx.push(m, "success"),
    error: (m: string) => ctx.push(m, "error"),
    info: (m: string) => ctx.push(m, "info"),
  };
}
