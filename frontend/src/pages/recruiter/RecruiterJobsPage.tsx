import { useMemo, useState } from "react";
import { Briefcase, Plus } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge } from "../../components/ui/Badge";
import DemoBanner from "../../components/ui/DemoBanner";
import EmptyState from "../../components/ui/EmptyState";
import { cn } from "../../lib/cn";
import { recruiterJobs, type RecruiterJob } from "../../data/demo";
import { relativeTime } from "../../lib/format";

type StatusFilter = "all" | RecruiterJob["status"];

const statusFilters: Array<{ id: StatusFilter; label: string }> = [
  { id: "all", label: "All" },
  { id: "open", label: "Open" },
  { id: "draft", label: "Draft" },
  { id: "closed", label: "Closed" },
];

const statusTone: Record<RecruiterJob["status"], "emerald" | "slate" | "rose"> = {
  open: "emerald",
  draft: "slate",
  closed: "rose",
};

export default function RecruiterJobsPage() {
  const [filter, setFilter] = useState<StatusFilter>("all");

  const jobs = useMemo(
    () => (filter === "all" ? recruiterJobs : recruiterJobs.filter((job) => job.status === filter)),
    [filter],
  );

  return (
    <div className="space-y-6">
      <header>
        <h1 className="text-2xl font-bold">Jobs</h1>
        <p className="mt-1 text-sm text-slate-400">
          {recruiterJobs.filter((job) => job.status === "open").length} open roles across your
          workspace.
        </p>
      </header>

      <DemoBanner note="Job records are sample data; publishing jobs arrives with the jobs API in Phase 3." />

      <Panel>
        <PanelHeader
          title="All jobs"
          description="Filter by status to see what needs attention."
          action={
            <button
              type="button"
              disabled
              title="Creating jobs requires the jobs API (Phase 3)"
              className="inline-flex cursor-not-allowed items-center gap-1.5 rounded-lg border border-white/10 bg-white/4 px-3 py-1.5 text-xs font-semibold text-slate-500 opacity-100"
            >
              <Plus className="h-3.5 w-3.5" aria-hidden="true" />
              New job · Phase 3
            </button>
          }
        />

        <div className="mb-4 flex flex-wrap gap-2" role="group" aria-label="Filter by status">
          {statusFilters.map((option) => (
            <button
              key={option.id}
              type="button"
              onClick={() => setFilter(option.id)}
              aria-pressed={filter === option.id}
              className={cn(
                "rounded-full border px-3.5 py-1.5 text-xs font-semibold transition",
                filter === option.id
                  ? "border-orbit-500/60 bg-orbit-500/15 text-orbit-200"
                  : "border-white/10 bg-white/3 text-slate-400 hover:border-white/25 hover:text-slate-200",
              )}
            >
              {option.label}
            </button>
          ))}
        </div>

        {jobs.length === 0 ? (
          <EmptyState
            icon={<Briefcase className="h-5 w-5" aria-hidden="true" />}
            title="No jobs with this status"
            description="Nothing in the sample dataset matches this filter right now."
            action={
              <button type="button" onClick={() => setFilter("all")} className="btn-ghost">
                Show all jobs
              </button>
            }
          />
        ) : (
          <div className="-mx-5 overflow-x-auto px-5">
            <table className="w-full min-w-[42rem] text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                  <th scope="col" className="pb-3 font-semibold">Role</th>
                  <th scope="col" className="pb-3 font-semibold">Location</th>
                  <th scope="col" className="pb-3 font-semibold">Owner</th>
                  <th scope="col" className="pb-3 font-semibold">Posted</th>
                  <th scope="col" className="pb-3 font-semibold">Status</th>
                  <th scope="col" className="pb-3 text-right font-semibold">Applicants</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-white/6">
                {jobs.map((job) => (
                  <tr key={job.id} className="transition hover:bg-white/2">
                    <td className="py-3.5 font-medium text-slate-100">{job.title}</td>
                    <td className="py-3.5 text-slate-400">{job.location}</td>
                    <td className="py-3.5 text-slate-500">{job.owner}</td>
                    <td className="py-3.5 text-slate-500">{relativeTime(job.postedAt)}</td>
                    <td className="py-3.5">
                      <Badge tone={statusTone[job.status]}>
                        {job.status.charAt(0).toUpperCase() + job.status.slice(1)}
                      </Badge>
                    </td>
                    <td className="py-3.5 text-right font-semibold tabular-nums text-slate-200">
                      {job.applicants}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
    </div>
  );
}
