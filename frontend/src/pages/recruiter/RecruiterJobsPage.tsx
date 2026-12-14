import { useState } from "react";
import { Briefcase, Pencil, Plus, Rocket, XCircle } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge } from "../../components/ui/Badge";
import EmptyState from "../../components/ui/EmptyState";
import Spinner from "../../components/ui/Spinner";
import { ErrorBlock, InlineError, LoadingBlock, SuccessNote } from "../../components/ui/AsyncStates";
import { JobForm } from "../../components/jobs/JobForm";
import { cn } from "../../lib/cn";
import { useAsync } from "../../lib/useAsync";
import {
  closeJob,
  errorMessage,
  fetchRecruiterJobs,
  publishJob,
  type Job,
  type JobStatus,
} from "../../lib/api";
import { relativeTime } from "../../lib/format";

type StatusFilter = "all" | JobStatus;

const statusFilters: Array<{ id: StatusFilter; label: string }> = [
  { id: "all", label: "All" },
  { id: "open", label: "Open" },
  { id: "draft", label: "Draft" },
  { id: "closed", label: "Closed" },
];

const statusTone: Record<JobStatus, "emerald" | "slate" | "rose"> = {
  open: "emerald",
  draft: "slate",
  closed: "rose",
};

type ActionKind = "publish" | "close";

export default function RecruiterJobsPage() {
  const [filter, setFilter] = useState<StatusFilter>("all");
  const [mode, setMode] = useState<"idle" | "create" | "edit">("idle");
  const [editingJob, setEditingJob] = useState<Job | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pendingAction, setPendingAction] = useState<{ id: number; kind: ActionKind } | null>(null);

  const { data, error: loadError, loading, reload } = useAsync(() => fetchRecruiterJobs(), []);

  const allJobs = data?.jobs ?? [];
  const jobs = filter === "all" ? allJobs : allJobs.filter((job) => job.status === filter);
  const openCount = allJobs.filter((job) => job.status === "open").length;

  function startCreate() {
    setMode("create");
    setEditingJob(null);
    setNotice(null);
    setError(null);
  }

  function startEdit(job: Job) {
    setMode("edit");
    setEditingJob(job);
    setNotice(null);
    setError(null);
  }

  async function runAction(kind: ActionKind, job: Job) {
    setPendingAction({ id: job.id, kind });
    setError(null);
    setNotice(null);
    try {
      if (kind === "publish") {
        await publishJob(job.id);
        setNotice(`${job.title} is live on the job board.`);
      } else {
        await closeJob(job.id);
        setNotice(`${job.title} is closed and no longer accepts applications.`);
      }
      reload();
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setPendingAction(null);
    }
  }

  return (
    <div className="space-y-6">
      <header>
        <h1 className="text-2xl font-bold">Jobs</h1>
        <p className="mt-1 text-sm text-slate-400">
          {data
            ? `${openCount} open role${openCount === 1 ? "" : "s"} across your workspace.`
            : "Loading your listings…"}
        </p>
      </header>

      {notice ? <SuccessNote>{notice}</SuccessNote> : null}
      {error ? <InlineError>{error}</InlineError> : null}

      {mode !== "idle" ? (
        <Panel>
          <PanelHeader
            title={mode === "edit" && editingJob ? `Edit ${editingJob.title}` : "New job listing"}
            description="Listings start as drafts until you publish them."
          />
          <JobForm
            job={mode === "edit" && editingJob ? editingJob : undefined}
            onCancel={() => {
              setMode("idle");
              setEditingJob(null);
            }}
            onDone={() => {
              const created = mode === "create";
              setMode("idle");
              setEditingJob(null);
              setNotice(created ? "Listing created as a draft." : "Listing saved.");
              reload();
            }}
          />
        </Panel>
      ) : null}

      <Panel>
        <PanelHeader
          title="All jobs"
          description="Filter by status to see what needs attention."
          action={
            mode === "idle" ? (
              <button
                type="button"
                onClick={startCreate}
                className="inline-flex items-center gap-1.5 rounded-lg border border-orbit-500/50 bg-orbit-500/15 px-3 py-1.5 text-xs font-semibold text-orbit-200 transition hover:bg-orbit-500/25"
              >
                <Plus className="h-3.5 w-3.5" aria-hidden="true" />
                New job
              </button>
            ) : null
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

        {loading && !data ? (
          <LoadingBlock label="Loading your listings" />
        ) : loadError && !data ? (
          <ErrorBlock
            error={loadError}
            onRetry={reload}
            title="We could not load your job listings"
          />
        ) : jobs.length === 0 ? (
          <EmptyState
            icon={<Briefcase className="h-5 w-5" aria-hidden="true" />}
            title={filter === "all" ? "No job listings yet" : "No jobs with this status"}
            description={
              filter === "all"
                ? "Create your first listing to start receiving applications."
                : "Nothing matches this filter right now."
            }
            action={
              filter === "all" ? (
                <button type="button" onClick={startCreate} className="btn-ghost">
                  Create a listing
                </button>
              ) : (
                <button type="button" onClick={() => setFilter("all")} className="btn-ghost">
                  Show all jobs
                </button>
              )
            }
          />
        ) : (
          <div className="-mx-5 overflow-x-auto px-5">
            <table className="w-full min-w-[52rem] text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                  <th scope="col" className="pb-3 font-semibold">Role</th>
                  <th scope="col" className="pb-3 font-semibold">Location</th>
                  <th scope="col" className="pb-3 font-semibold">Owner</th>
                  <th scope="col" className="pb-3 font-semibold">Posted</th>
                  <th scope="col" className="pb-3 font-semibold">Status</th>
                  <th scope="col" className="pb-3 text-right font-semibold">Applicants</th>
                  <th scope="col" className="pb-3 text-right font-semibold">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-white/6">
                {jobs.map((job) => {
                  const isPending = pendingAction?.id === job.id;
                  return (
                    <tr key={job.id} className="transition hover:bg-white/2">
                      <td className="py-3.5 font-medium text-slate-100">{job.title}</td>
                      <td className="py-3.5 text-slate-400">{job.location}</td>
                      <td className="py-3.5 text-slate-500">{job.owner_name ?? "—"}</td>
                      <td className="py-3.5 text-slate-500">
                        {relativeTime(job.published_at ?? job.created_at)}
                      </td>
                      <td className="py-3.5">
                        <Badge tone={statusTone[job.status]}>
                          {job.status.charAt(0).toUpperCase() + job.status.slice(1)}
                        </Badge>
                      </td>
                      <td className="py-3.5 text-right font-semibold tabular-nums text-slate-200">
                        {job.applicants}
                      </td>
                      <td className="py-3.5 text-right">
                        <span className="inline-flex flex-wrap justify-end gap-2">
                          <button
                            type="button"
                            onClick={() => startEdit(job)}
                            disabled={isPending}
                            className="inline-flex items-center gap-1 rounded-md border border-white/10 bg-white/3 px-2.5 py-1.5 text-xs font-semibold text-slate-300 transition hover:border-white/25 disabled:opacity-60"
                          >
                            <Pencil className="h-3.5 w-3.5" aria-hidden="true" />
                            Edit
                          </button>
                          {job.status !== "open" ? (
                            <button
                              type="button"
                              onClick={() => runAction("publish", job)}
                              disabled={isPending}
                              className="inline-flex items-center gap-1 rounded-md border border-emerald-400/30 bg-emerald-400/10 px-2.5 py-1.5 text-xs font-semibold text-emerald-200 transition hover:bg-emerald-400/20 disabled:opacity-60"
                            >
                              {isPending && pendingAction?.kind === "publish" ? (
                                <Spinner label="Publishing…" />
                              ) : (
                                <>
                                  <Rocket className="h-3.5 w-3.5" aria-hidden="true" />
                                  {job.status === "closed" ? "Republish" : "Publish"}
                                </>
                              )}
                            </button>
                          ) : (
                            <button
                              type="button"
                              onClick={() => runAction("close", job)}
                              disabled={isPending}
                              className="inline-flex items-center gap-1 rounded-md border border-white/10 bg-white/3 px-2.5 py-1.5 text-xs font-semibold text-slate-400 transition hover:border-rose-400/40 hover:text-rose-300 disabled:opacity-60"
                            >
                              {isPending && pendingAction?.kind === "close" ? (
                                <Spinner label="Closing…" />
                              ) : (
                                <>
                                  <XCircle className="h-3.5 w-3.5" aria-hidden="true" />
                                  Close
                                </>
                              )}
                            </button>
                          )}
                        </span>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
    </div>
  );
}
