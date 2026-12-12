import { cn } from "../../lib/cn";

/** Horizontal progress bar with an accessible value. */
export default function ProgressBar({
  value,
  max = 100,
  tone = "violet",
  className,
  label,
}: {
  value: number;
  max?: number;
  tone?: "violet" | "sky" | "emerald" | "amber" | "rose";
  className?: string;
  label?: string;
}) {
  const pct = Math.max(0, Math.min(100, Math.round((value / max) * 100)));
  const barColor = {
    violet: "bg-orbit-500",
    sky: "bg-sky-400",
    emerald: "bg-emerald-400",
    amber: "bg-amber-400",
    rose: "bg-rose-400",
  }[tone];

  return (
    <div
      role="progressbar"
      aria-valuenow={pct}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-label={label}
      className={cn("h-2 w-full overflow-hidden rounded-full bg-white/6", className)}
    >
      <div
        className={cn("h-full rounded-full transition-all duration-500", barColor)}
        style={{ width: `${pct}%` }}
      />
    </div>
  );
}
