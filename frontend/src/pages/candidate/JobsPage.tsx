import { useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { ArrowRight, MapPin, Search, SearchX, Wallet } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge, MatchScore } from "../../components/ui/Badge";
import DemoBanner from "../../components/ui/DemoBanner";
import EmptyState from "../../components/ui/EmptyState";
import { cn } from "../../lib/cn";
import { recommendedJobs } from "../../data/demo";
import { relativeTime } from "../../lib/format";

const modes = ["All", "Remote", "Hybrid", "On-site"] as const;
type Mode = (typeof modes)[number];

export default function JobsPage() {
  const [query, setQuery] = useState("");
  const [mode, setMode] = useState<Mode>("All");

  const jobs = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return recommendedJobs.filter((job) => {
      const matchesMode = mode === "All" || job.workMode === mode;
      if (!matchesMode) return false;
      if (!needle) return true;
      return (
        job.title.toLowerCase().includes(needle) ||
        job.company.toLowerCase().includes(needle) ||
        job.location.toLowerCase().includes(needle) ||
        job.skills.some((skill) => skill.toLowerCase().includes(needle))
      );
    });
  }, [query, mode]);

  return (
    <div className="space-y-6">
      <header>
        <h1 className="text-2xl font-bold">Recommended jobs</h1>
        <p className="mt-1 text-sm text-slate-400">
          Ranked by match against your skills and preferences.
        </p>
      </header>

      <DemoBanner note="Job listings are sample data; live matching arrives with the AI service in Phase 3." />

      <Panel>
        <PanelHeader
          title="Job board"
          description="Search by title, company, location or skill."
          action={<Badge tone="slate">{jobs.length} of {recommendedJobs.length}</Badge>}
        />

        <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
          <div className="relative flex-1">
            <Search
              className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-slate-500"
              aria-hidden="true"
            />
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Try “React”, “Berlin” or “Stripe”…"
              aria-label="Search jobs"
              className="field pl-10"
            />
          </div>
          <div className="flex flex-wrap gap-2" role="group" aria-label="Filter by work mode">
            {modes.map((option) => (
              <button
                key={option}
                type="button"
                onClick={() => setMode(option)}
                aria-pressed={mode === option}
                className={cn(
                  "rounded-full border px-3.5 py-1.5 text-xs font-semibold transition",
                  mode === option
                    ? "border-orbit-500/60 bg-orbit-500/15 text-orbit-200"
                    : "border-white/10 bg-white/3 text-slate-400 hover:border-white/25 hover:text-slate-200",
                )}
              >
                {option}
              </button>
            ))}
          </div>
        </div>

        <div className="mt-5">
          {jobs.length === 0 ? (
            <EmptyState
              icon={<SearchX className="h-5 w-5" aria-hidden="true" />}
              title="No jobs match that search"
              description="Try a different keyword or clear the filters to see the full sample list."
              action={
                <button
                  type="button"
                  onClick={() => {
                    setQuery("");
                    setMode("All");
                  }}
                  className="btn-ghost"
                >
                  Clear search and filters
                </button>
              }
            />
          ) : (
            <ul className="grid gap-4 md:grid-cols-2">
              {jobs.map((job) => (
                <li key={job.id}>
                  <Link
                    to={`/candidate/jobs/${job.id}`}
                    className="group flex h-full flex-col rounded-lg border border-white/8 bg-white/2 p-5 transition hover:border-orbit-500/40 hover:bg-white/4"
                  >
                    <div className="flex items-start justify-between gap-3">
                      <span className="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-lg bg-gradient-to-br from-orbit-600/70 to-ink-800 text-xs font-bold text-orbit-200 ring-1 ring-white/10">
                        {job.companyInitials}
                      </span>
                      <MatchScore score={job.matchScore} />
                    </div>

                    <h2 className="mt-3.5 text-base font-semibold text-slate-100 group-hover:text-white">
                      {job.title}
                    </h2>
                    <p className="mt-0.5 text-sm text-slate-400">
                      {job.company} · {job.employmentType}
                    </p>

                    <div className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1.5 text-xs text-slate-500">
                      <span className="inline-flex items-center gap-1.5">
                        <MapPin className="h-3.5 w-3.5" aria-hidden="true" />
                        {job.location}
                      </span>
                      <span className="inline-flex items-center gap-1.5">
                        <Wallet className="h-3.5 w-3.5" aria-hidden="true" />
                        {job.salary}
                      </span>
                      <span>{relativeTime(job.postedAt)}</span>
                    </div>

                    <div className="mt-3.5 flex flex-wrap gap-1.5">
                      <Badge tone="slate">{job.workMode}</Badge>
                      {job.skills.slice(0, 3).map((skill) => (
                        <Badge key={skill} tone="violet">
                          {skill}
                        </Badge>
                      ))}
                    </div>

                    <span className="mt-4 inline-flex items-center gap-1 text-sm font-semibold text-orbit-400">
                      View details
                      <ArrowRight
                        className="h-4 w-4 transition group-hover:translate-x-0.5"
                        aria-hidden="true"
                      />
                    </span>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </div>
      </Panel>
    </div>
  );
}
