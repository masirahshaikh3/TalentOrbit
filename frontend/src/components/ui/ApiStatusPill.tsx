import { useCallback, useEffect, useState } from "react";
import { CloudOff, RefreshCw, Wifi } from "lucide-react";
import { API_BASE_URL, fetchApiHealth } from "../../lib/api";
import Spinner from "./Spinner";
import { cn } from "../../lib/cn";

type Status =
  | { kind: "checking" }
  | { kind: "online"; version?: string }
  | { kind: "offline"; message: string };

/**
 * Live connectivity indicator for the Go API.
 *
 * It performs a real `GET /api/v1/health` request — there is no simulated
 * "connected" state, and the retry button re-runs the probe.
 */
export default function ApiStatusPill() {
  const [status, setStatus] = useState<Status>({ kind: "checking" });

  const probe = useCallback(async () => {
    setStatus({ kind: "checking" });
    try {
      const payload = await fetchApiHealth();
      setStatus({ kind: "online", version: payload.version });
    } catch (error) {
      setStatus({
        kind: "offline",
        message: error instanceof Error ? error.message : "API unreachable",
      });
    }
  }, []);

  useEffect(() => {
    void probe();
  }, [probe]);

  if (status.kind === "checking") {
    return (
      <span className="hidden items-center gap-2 rounded-full border border-white/10 bg-white/4 px-3 py-1.5 text-xs text-slate-400 sm:inline-flex">
        <Spinner className="h-3.5 w-3.5" label="" />
        API check…
      </span>
    );
  }

  if (status.kind === "online") {
    return (
      <span
        title={`Go API reachable at ${API_BASE_URL}`}
        className="hidden items-center gap-2 rounded-full border border-emerald-400/25 bg-emerald-400/10 px-3 py-1.5 text-xs font-medium text-emerald-300 sm:inline-flex"
      >
        <Wifi className="h-3.5 w-3.5" aria-hidden="true" />
        API online
        {status.version ? <span className="text-emerald-400/70">v{status.version}</span> : null}
      </span>
    );
  }

  return (
    <span
      title={`${status.message} — start it with: make api`}
      className="inline-flex items-center gap-2 rounded-full border border-amber-400/25 bg-amber-400/10 px-3 py-1.5 text-xs font-medium text-amber-300"
    >
      <CloudOff className="h-3.5 w-3.5" aria-hidden="true" />
      <span className="max-w-[9rem] truncate">API offline</span>
      <button
        type="button"
        onClick={() => void probe()}
        className={cn(
          "inline-flex items-center gap-1 rounded-full border border-amber-400/30 px-2 py-0.5 text-[11px] font-semibold",
          "transition hover:bg-amber-400/20",
        )}
      >
        <RefreshCw className="h-3 w-3" aria-hidden="true" />
        Retry
      </button>
    </span>
  );
}
