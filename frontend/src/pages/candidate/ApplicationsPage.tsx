import { useState } from "react";
import { Link } from "react-router-dom";
import { ArrowRight, FileText, Inbox } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge, StageBadge } from "../../components/ui/Badge";
import EmptyState from "../../components/ui/EmptyState";
import { ErrorBlock, LoadingBlock } from "../../components/ui/AsyncStates";
import { cn } from "../../lib/cn";
import { useAsync } from "../../lib/useAsync";
import { fetchMyApplications, type ApplicationStage } from "../../lib/api";
import { formatDate, relativeTime } from "../../lib/format";

type Filter = "all" | ApplicationStage;

const filters: Array<{ id: Filter; label: string }> = [
  { id: "all", label: "All" },
  { id: "applied", label: "Applied" },
  { id: "screening", label: "Screening" },
  { id: "interview", label: "Interview" },
  { id: "offer", label: "Offer" },
  { id: "rejected", label: "Not progressing" },
];

export default function ApplicationsPage() {
  const [filter, setFilter] = useState<Filter>("all");

  const { data, error, loading, reload } = useAsync(
    () => fetchMyApplications(filter === "all" ? undefined : filter),
    [filter],
  );

  const applications = data ? data.applications : [];
  const activeCount = applications.length;

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold">Applications</h1>
          <p className="mt-1 text-sm text-slate-400">
            {data
              ? `${activeCount} application${activeCount === 1 ? "" : "s"} tracked.`
              : "Loading your applications…"}
          </p>
        </div>
        <Link to="/candidate/jobs" className="btn-primary">
          Find more jobs
          <ArrowRight className="h-4 w-4" aria-hidden="true" />
        </Link>
      </header>

      <Panel>
        <PanelHeader
          title="All applications"
          description="Filter by pipeline stage to focus your follow-ups."
          action={
            <Badge tone="slate">
              {data ? `${activeCount} shown` : "Loading…"}
            </Badge>
          }
        />

        <div className="mb-4 flex flex-wrap gap-2" role="group" aria-label="Filter by stage">
          {filters.map((option) => (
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

        {loading && !data ? (
          <LoadingBlock label="Loading applications" />
        ) : error && !data ? (
          <ErrorBlock
            error={error}
            onRetry={reload}
            title="We could not load your applications"
          />
        ) : applications.length === 0 ? (
          <EmptyState
            icon={<Inbox className="h-5 w-5" aria-hidden="true" />}
            title={filter === "all" ? "No applications yet" : "Nothing in this stage"}
            description={
              filter === "all"
                ? "When you apply to a role it will appear here with its current stage."
                : "No applications currently sit in this stage. Pick another filter to keep reviewing."
            }
            action={
              filter === "all" ? (
                <Link to="/candidate/jobs" className="btn-ghost">
                  Browse jobs
                </Link>
              ) : (
                <button type="button" onClick={() => setFilter("all")} className="btn-ghost">
                  Show all applications
                </button>
              )
            }
          />
        ) : (
          <div className="-mx-5 overflow-x-auto px-5">
            <table className="w-full min-w-[44rem] text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                  <th scope="col" className="pb-3 font-semibold">Company</th>
                  <th scope="col" className="pb-3 font-semibold">Position</th>
                  <th scope="col" className="pb-3 font-semibold">Location</th>
                  <th scope="col" className="pb-3 font-semibold">Applied</th>
                  <th scope="col" className="pb-3 font-semibold">Stage</th>
                  <th scope="col" className="pb-3 text-right font-semibold">CV</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-white/6">
                {applications.map((app) => (
                  <tr key={app.id} className="transition hover:bg-white/2">
                    <td className="py-3.5">
                      <span className="flex items-center gap-2.5 font-medium text-slate-100">
                        <FileText className="h-4 w-4 text-slate-500" aria-hidden="true" />
                        {app.job_company}
                      </span>
                    </td>
                    <td className="py-3.5 text-slate-400">{app.job_title}</td>
                    <td className="py-3.5 text-slate-500">{app.job_location}</td>
                    <td className="py-3.5 text-slate-500" title={formatDate(app.applied_at)}>
                      {relativeTime(app.applied_at)}
                    </td>
                    <td className="py-3.5">
                      <StageBadge stage={app.status} />
                    </td>
                    <td className="py-3.5 text-right text-slate-500">{app.cv_name || "—"}</td>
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
