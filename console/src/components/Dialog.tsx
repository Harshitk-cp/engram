import { createContext, useCallback, useContext, useState } from "react";

type ConfirmOpts = { title?: string; message: string; confirmLabel?: string; danger?: boolean };
type PromptOpts = {
  title?: string;
  message: string;
  placeholder?: string;
  defaultValue?: string;
  confirmLabel?: string;
  danger?: boolean;
  multiline?: boolean;
  required?: boolean;
};

type DialogState =
  | { kind: "confirm"; opts: ConfirmOpts; resolve: (v: boolean) => void }
  | { kind: "prompt"; opts: PromptOpts; resolve: (v: string | null) => void }
  | null;

const Ctx = createContext<{
  confirm: (opts: ConfirmOpts) => Promise<boolean>;
  prompt: (opts: PromptOpts) => Promise<string | null>;
} | null>(null);

// DialogProvider renders a styled modal in place of window.confirm / window.prompt.
// Pages call the imperative useConfirm()/usePrompt() hooks, which resolve a promise
// so adoption is a near 1:1 swap for the old browser dialogs.
export function DialogProvider({ children }: { children: React.ReactNode }) {
  const [state, setState] = useState<DialogState>(null);
  const [value, setValue] = useState("");

  const confirm = useCallback(
    (opts: ConfirmOpts) => new Promise<boolean>((resolve) => setState({ kind: "confirm", opts, resolve })),
    []
  );
  const prompt = useCallback(
    (opts: PromptOpts) =>
      new Promise<string | null>((resolve) => {
        setValue(opts.defaultValue ?? "");
        setState({ kind: "prompt", opts, resolve });
      }),
    []
  );

  const close = (result: boolean | string | null) => {
    setState((s) => {
      if (s) (s.resolve as (v: boolean | string | null) => void)(result);
      return null;
    });
    setValue("");
  };
  const cancel = () => close(state?.kind === "confirm" ? false : null);

  const submitDisabled =
    state?.kind === "prompt" && (state.opts.required ?? false) && !value.trim();

  return (
    <Ctx.Provider value={{ confirm, prompt }}>
      {children}
      {state && (
        <div
          className="modal-overlay"
          onMouseDown={(e) => {
            if (e.target === e.currentTarget) cancel();
          }}
          onKeyDown={(e) => {
            if (e.key === "Escape") cancel();
          }}
        >
          <div className="modal-card" role="dialog" aria-modal="true">
            {state.opts.title && <h3 className="modal-title">{state.opts.title}</h3>}
            <p className="modal-message">{state.opts.message}</p>
            {state.kind === "prompt" &&
              (state.opts.multiline ? (
                <textarea
                  autoFocus
                  rows={3}
                  value={value}
                  placeholder={state.opts.placeholder}
                  onChange={(e) => setValue(e.target.value)}
                />
              ) : (
                <input
                  autoFocus
                  value={value}
                  placeholder={state.opts.placeholder}
                  onChange={(e) => setValue(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" && !submitDisabled) close(value);
                  }}
                />
              ))}
            <div className="modal-actions">
              <button className="secondary" onClick={cancel}>Cancel</button>
              <button
                className={state.opts.danger ? "danger-solid" : ""}
                disabled={submitDisabled}
                onClick={() => close(state.kind === "confirm" ? true : value)}
              >
                {state.opts.confirmLabel ?? (state.kind === "confirm" ? "Confirm" : "Submit")}
              </button>
            </div>
          </div>
        </div>
      )}
    </Ctx.Provider>
  );
}

export function useConfirm() {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("useConfirm must be used within DialogProvider");
  return ctx.confirm;
}

export function usePrompt() {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("usePrompt must be used within DialogProvider");
  return ctx.prompt;
}
