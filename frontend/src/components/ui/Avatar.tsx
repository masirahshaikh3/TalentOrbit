import { cn } from "../../lib/cn";

const palette = [
  "from-orbit-600/80 to-orbit-700/60 text-orbit-200",
  "from-sky-600/70 to-sky-700/50 text-sky-100",
  "from-emerald-600/70 to-emerald-700/50 text-emerald-100",
  "from-amber-600/70 to-amber-700/50 text-amber-100",
  "from-rose-600/70 to-rose-700/50 text-rose-100",
  "from-cyan-600/70 to-cyan-700/50 text-cyan-100",
];

/** Deterministic colour pick so a person keeps the same avatar colour. */
function colorFor(seed: string): string {
  let hash = 0;
  for (const ch of seed) hash = (hash * 31 + ch.charCodeAt(0)) >>> 0;
  return palette[hash % palette.length];
}

export default function Avatar({
  name,
  initials,
  size = "md",
  className,
}: {
  name: string;
  initials: string;
  size?: "sm" | "md" | "lg";
  className?: string;
}) {
  const dimension =
    size === "sm" ? "h-8 w-8 text-[11px]" : size === "lg" ? "h-14 w-14 text-base" : "h-10 w-10 text-xs";

  return (
    <span
      role="img"
      aria-label={name}
      title={name}
      className={cn(
        "inline-flex shrink-0 items-center justify-center rounded-full bg-gradient-to-br font-semibold ring-1 ring-white/10",
        dimension,
        colorFor(name),
        className,
      )}
    >
      {initials}
    </span>
  );
}
