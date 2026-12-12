import type { ReactNode } from "react";

/** Placeholder shown when a list genuinely has nothing to display. */
export default function EmptyState({
  icon,
  title,
  description,
  action,
}: {
  icon: ReactNode;
  title: string;
  description: string;
  action?: ReactNode;
}) {
  return (
    <div className="flex flex-col items-center justify-center rounded-lg border border-dashed border-white/10 bg-white/2 px-6 py-10 text-center">
      <span
        aria-hidden="true"
        className="mb-3 inline-flex h-11 w-11 items-center justify-center rounded-full bg-orbit-500/12 text-orbit-300 ring-1 ring-orbit-500/30"
      >
        {icon}
      </span>
      <h3 className="text-sm font-semibold text-slate-100">{title}</h3>
      <p className="mt-1 max-w-sm text-sm text-slate-400">{description}</p>
      {action ? <div className="mt-4">{action}</div> : null}
    </div>
  );
}
