import type { ReactNode } from "react";
import { cn } from "../../lib/cn";

interface StatCardProps {
  label: string;
  value: ReactNode;
  hint?: string;
  icon: ReactNode;
  accent?: "violet" | "sky" | "emerald" | "amber";
}

const accents = {
  violet: "from-orbit-500/20 to-orbit-600/5 text-orbit-300 ring-orbit-500/30",
  sky: "from-sky-500/20 to-sky-600/5 text-sky-300 ring-sky-500/30",
  emerald: "from-emerald-500/20 to-emerald-600/5 text-emerald-300 ring-emerald-500/30",
  amber: "from-amber-500/20 to-amber-600/5 text-amber-300 ring-amber-500/30",
};

/** Overview metric card used at the top of both dashboards. */
export default function StatCard({
  label,
  value,
  hint,
  icon,
  accent = "violet",
}: StatCardProps) {
  return (
    <div className="panel panel-hover flex items-start gap-4 p-5">
      <span
        className={cn(
          "inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-lg bg-gradient-to-br ring-1",
          accents[accent],
        )}
        aria-hidden="true"
      >
        {icon}
      </span>
      <div className="min-w-0">
        <p className="text-xs font-semibold uppercase tracking-wide text-slate-400">{label}</p>
        <p className="mt-1 text-3xl font-bold tabular-nums text-slate-50">{value}</p>
        {hint ? <p className="mt-1 truncate text-xs text-slate-500">{hint}</p> : null}
      </div>
    </div>
  );
}
