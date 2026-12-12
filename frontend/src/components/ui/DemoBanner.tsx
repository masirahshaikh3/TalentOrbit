import { Badge } from "./Badge";
import { Beaker } from "lucide-react";

/**
 * Honest labelling for the dashboards: the domain data shown is a curated
 * sample because the domain API does not exist yet.
 */
export default function DemoBanner({ note }: { note?: string }) {
  return (
    <div className="flex items-start gap-3 rounded-lg border border-orbit-500/25 bg-orbit-500/8 px-4 py-3 text-sm text-orbit-200/90">
      <Beaker className="mt-0.5 h-4 w-4 shrink-0 text-orbit-300" aria-hidden="true" />
      <p>
        <span className="font-semibold text-orbit-200">Demo data.</span>{" "}
        {note ??
          "Domain endpoints (jobs, applications, pipelines) arrive in Phase 3 — these dashboards render a curated sample dataset instead of simulated API responses."}
      </p>
      <Badge tone="violet" className="ml-auto hidden shrink-0 md:inline-flex">
        Sample
      </Badge>
    </div>
  );
}
