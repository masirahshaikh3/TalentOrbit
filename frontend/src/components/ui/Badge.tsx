import type { ReactNode } from "react";
import type { ApplicationStage } from "../../data/demo";
import { cn } from "../../lib/cn";

type Tone =
  | "slate"
  | "sky"
  | "violet"
  | "amber"
  | "emerald"
  | "rose"
  | "cyan";

const tones: Record<Tone, string> = {
  slate: "border-white/10 bg-white/5 text-slate-300",
  sky: "border-sky-400/25 bg-sky-400/10 text-sky-300",
  violet: "border-orbit-400/25 bg-orbit-500/12 text-orbit-300",
  amber: "border-amber-400/25 bg-amber-400/10 text-amber-300",
  emerald: "border-emerald-400/25 bg-emerald-400/10 text-emerald-300",
  rose: "border-rose-400/25 bg-rose-400/10 text-rose-300",
  cyan: "border-cyan-400/25 bg-cyan-400/10 text-cyan-300",
};

export function Badge({
  children,
  tone = "slate",
  className,
}: {
  children: ReactNode;
  tone?: Tone;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-xs font-medium whitespace-nowrap",
        tones[tone],
        className,
      )}
    >
      {children}
    </span>
  );
}

const stageMeta: Record<ApplicationStage, { label: string; tone: Tone }> = {
  applied: { label: "Applied", tone: "sky" },
  screening: { label: "Screening", tone: "violet" },
  interview: { label: "Interview", tone: "amber" },
  offer: { label: "Offer", tone: "emerald" },
  rejected: { label: "Not progressing", tone: "rose" },
};

/** Human-readable badge for an application pipeline stage. */
export function StageBadge({ stage }: { stage: ApplicationStage }) {
  const meta = stageMeta[stage];
  return <Badge tone={meta.tone}>{meta.label}</Badge>;
}

/** Match score with a colour that reflects how strong it is. */
export function MatchScore({ score }: { score: number }) {
  const tone = score >= 90 ? "emerald" : score >= 80 ? "violet" : score >= 70 ? "amber" : "rose";
  return <Badge tone={tone}>{score}% match</Badge>;
}
