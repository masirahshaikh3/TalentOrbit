import type { ReactNode } from "react";
import { AlertTriangle, RefreshCw } from "lucide-react";
import Spinner from "./Spinner";
import { errorMessage } from "../../lib/api";

/** Centred spinner used while a page's first payload is on its way. */
export function LoadingBlock({ label = "Loading" }: { label?: string }) {
  return (
    <div
      role="status"
      aria-live="polite"
      className="flex items-center justify-center rounded-lg border border-white/8 bg-white/2 px-6 py-10"
    >
      <Spinner label={label} />
    </div>
  );
}

/**
 * Failure state for a data panel. The backend's own message is shown verbatim
 * so the user is never told "success" or given a vague excuse.
 */
export function ErrorBlock({
  error,
  onRetry,
  title = "We could not load this",
  compact = false,
}: {
  error: unknown;
  onRetry?: () => void;
  title?: string;
  compact?: boolean;
}) {
  return (
    <div
      role="alert"
      className={`flex flex-col items-center justify-center rounded-lg border border-rose-400/25 bg-rose-400/6 text-center ${
        compact ? "px-4 py-6" : "px-6 py-10"
      }`}
    >
      <span
        aria-hidden="true"
        className="mb-3 inline-flex h-10 w-10 items-center justify-center rounded-full bg-rose-400/12 text-rose-300 ring-1 ring-rose-400/30"
      >
        <AlertTriangle className="h-5 w-5" />
      </span>
      <h3 className="text-sm font-semibold text-slate-100">{title}</h3>
      <p className="mt-1 max-w-md text-sm text-slate-400">{errorMessage(error)}</p>
      {onRetry ? (
        <button type="button" onClick={onRetry} className="btn-ghost mt-4">
          <RefreshCw className="h-4 w-4" aria-hidden="true" />
          Try again
        </button>
      ) : null}
    </div>
  );
}

/** Small inline banner for a failed mutation inside an otherwise loaded page. */
export function InlineError({ children }: { children: ReactNode }) {
  return (
    <p role="alert" className="rounded-lg border border-rose-400/25 bg-rose-400/8 px-3.5 py-2.5 text-sm text-rose-200">
      {children}
    </p>
  );
}

/** Confirmation banner for an action the backend actually completed. */
export function SuccessNote({ children }: { children: ReactNode }) {
  return (
    <p
      role="status"
      aria-live="polite"
      className="rounded-lg border border-emerald-400/25 bg-emerald-400/8 px-3.5 py-2.5 text-sm text-emerald-200"
    >
      {children}
    </p>
  );
}
