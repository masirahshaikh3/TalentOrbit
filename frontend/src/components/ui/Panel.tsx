import type { ReactNode } from "react";
import { cn } from "../../lib/cn";

/** Panel wrapper used for every dashboard section. */
export function Panel({
  children,
  className,
}: {
  children: ReactNode;
  className?: string;
}) {
  return <section className={cn("panel p-5", className)}>{children}</section>;
}

/** Panel with a title, optional description and right-hand action slot. */
export function PanelHeader({
  title,
  description,
  action,
  className,
}: {
  title: string;
  description?: string;
  action?: ReactNode;
  className?: string;
}) {
  return (
    <header className={cn("mb-4 flex flex-wrap items-start justify-between gap-3", className)}>
      <div>
        <h2 className="text-base font-semibold text-slate-50">{title}</h2>
        {description ? (
          <p className="mt-0.5 text-sm text-slate-400">{description}</p>
        ) : null}
      </div>
      {action}
    </header>
  );
}
