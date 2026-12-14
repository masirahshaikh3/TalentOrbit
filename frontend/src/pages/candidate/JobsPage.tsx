import { useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { ArrowRight, MapPin, Search, SearchX, Wallet } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge, MatchScore } from "../../components/ui/Badge";
import EmptyState from "../../components/ui/EmptyState";
import { ErrorBlock, LoadingBlock } from "../../components/ui/AsyncStates";
import { cn } from "../../lib/cn";
import { useAsync, useDebounced } from "../../lib/useAsync";
import { searchJobs } from "../../lib/api";
import { formatSalary, initialsOf, relativeTime } from "../../lib/format";

const modes = ["All", "Remote", "Hybrid", "On-site"] as const;
type Mode = (typeof modes)[number];

const employmentTypes = ["Full-time", "Part-time", "Contract", "Internship"] as const;
const experienceLevels = ["Junior", "Mid", "Senior", "Lead"] as const;

export default function JobsPage() {
  const [query, setQuery] = useState("");
  const [mode, setMode] = useState<Mode>("All");
  const [location, setLocation] = useState("");
  const [employmentType, setEmploymentType] = useState("");
  const [experience, setExperience] = useState("");

  const filters = useMemo(
    () => ({
      query: query.trim() || undefined,
      location: location.trim() || undefined,
      work_mode: mode === "All" ? undefined : mode,
      employment_type: employmentType || undefined,
      experience: experience || undefined,
    }),
    [query, location, mode, employmentType, experience],
  );

  const debouncedFilters = useDebounced(filters, 300);
  const { data, error, loading, reload } = useAsync(
    () => searchJobs(debouncedFilters),
    [debouncedFilters],
  );

  const jobs = data ? data.jobs : [];
  const total = data ? data.total : 0;

  const clearFilters = () => {
    setQuery("");
    setMode("All");
    setLocation("");
    setEmploymentType("");
    setExperience("");
  };

  return (
    <div className="space-y-6">
      <header>
        <h1 className="text-2xl font-bold">Recommended jobs</h1>
        <p className="mt-1 text-sm text-slate-400">
          Ranked by match against your skills and preferences.
        </p>
      </header>

      <Panel>
        <PanelHeader
          title="Job board"
          description="Search by title, company, location or skill."
          action={
            <Badge tone="slate">
              {data ? `${jobs.length} of ${total}` : "Loading…"}
            </Badge>
          }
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

        <div className="mt-3 grid gap-3 sm:grid-cols-3">
          <input
            type="text"
            value={location}
            onChange={(event) => setLocation(event.target.value)}
            placeholder="Location"
            aria-label="Filter by location"
            className="field"
          />
          <select
            value={employmentType}
            onChange={(event) => setEmploymentType(event.target.value)}
            aria-label="Filter by employment type"
            className="field"
          >
            <option value="">Any employment type</option>
            {employmentTypes.map((option) => (
              <option key={option} value={option}>
                {option}
              </option>
            ))}
          </select>
          <select
            value={experience}
            onChange={(event) => setExperience(event.target.value)}
            aria-label="Filter by experience level"
            className="field"
          >
            <option value="">Any experience level</option>
            {experienceLevels.map((option) => (
              <option key={option} value={option}>
                {option}
              </option>
            ))}
          </select>
        </div>

        <div className="mt-5">
          {loading && !data ? (
            <LoadingBlock label="Searching jobs" />
          ) : error && !data ? (
            <ErrorBlock
              error={error}
              onRetry={reload}
              title="We could not load the job board"
            />
          ) : jobs.length === 0 ? (
            <EmptyState
              icon={<SearchX className="h-5 w-5" aria-hidden="true" />}
              title="No jobs match that search"
              description="Try a different keyword or clear the filters to see every open role."
              action={
                <button type="button" onClick={clearFilters} className="btn-ghost">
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
                        {initialsOf(job.company)}
                      </span>
                      {job.match_score !== null ? <MatchScore score={job.match_score} /> : null}
                    </div>

                    <h2 className="mt-3.5 text-base font-semibold text-slate-100 group-hover:text-white">
                      {job.title}
                    </h2>
                    <p className="mt-0.5 text-sm text-slate-400">
                      {job.company} · {job.employment_type}
                    </p>

                    <div className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1.5 text-xs text-slate-500">
                      <span className="inline-flex items-center gap-1.5">
                        <MapPin className="h-3.5 w-3.5" aria-hidden="true" />
                        {job.location}
                      </span>
                      <span className="inline-flex items-center gap-1.5">
                        <Wallet className="h-3.5 w-3.5" aria-hidden="true" />
                        {formatSalary(job.salary_min, job.salary_max, job.salary_currency) ||
                          "Salary not listed"}
                      </span>
                      <span>{relativeTime(job.published_at ?? job.created_at)}</span>
                    </div>

                    <div className="mt-3.5 flex flex-wrap gap-1.5">
                      <Badge tone="slate">{job.work_mode}</Badge>
                      {job.skills.slice(0, 3).map((skill) => (
                        <Badge key={skill.name} tone="violet">
                          {skill.name}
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
