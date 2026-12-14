import { useState } from "react";
import { Search, SearchX, Users } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge, StageBadge } from "../../components/ui/Badge";
import EmptyState from "../../components/ui/EmptyState";
import Avatar from "../../components/ui/Avatar";
import { ErrorBlock, LoadingBlock } from "../../components/ui/AsyncStates";
import { cn } from "../../lib/cn";
import { useAsync, useDebounced } from "../../lib/useAsync";
import { fetchTalentPool, type ApplicationStage } from "../../lib/api";
import { initialsOf, relativeTime } from "../../lib/format";

type StageFilter = "all" | ApplicationStage;

const stageFilters: Array<{ id: StageFilter; label: string }> = [
  { id: "all", label: "All stages" },
  { id: "applied", label: "Applied" },
  { id: "screening", label: "Screening" },
  { id: "interview", label: "Interview" },
  { id: "offer", label: "Offer" },
  { id: "rejected", label: "Not progressing" },
];

const MAX_VISIBLE_SKILLS = 4;

export default function CandidatesPage() {
  const [query, setQuery] = useState("");
  const [stage, setStage] = useState<StageFilter>("all");
  const debouncedQuery = useDebounced(query, 300);

  const { data, error, loading, reload } = useAsync(
    () => fetchTalentPool(debouncedQuery || undefined),
    [debouncedQuery],
  );

  const pool = data?.candidates ?? [];
  const candidates = stage === "all" ? pool : pool.filter((candidate) => candidate.status === stage);

  return (
    <div className="space-y-6">
      <header>
        <h1 className="text-2xl font-bold">Candidates</h1>
        <p className="mt-1 text-sm text-slate-400">
          {data
            ? `${pool.length} candidate${pool.length === 1 ? "" : "s"} in your talent pool.`
            : "Loading your talent pool…"}
        </p>
      </header>

      <Panel>
        <PanelHeader
          title="Talent pool"
          description="Search by name, email, role or skill."
          action={
            <Badge tone="slate">
              {loading && !data ? "Searching…" : `${candidates.length} of ${pool.length}`}
            </Badge>
          }
        />

        <div className="flex flex-col gap-3 lg:flex-row lg:items-center">
          <div className="relative flex-1">
            <Search
              className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-slate-500"
              aria-hidden="true"
            />
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Try “Go”, “platform” or a name…"
              aria-label="Search candidates"
              className="field pl-10"
            />
          </div>
          <div className="flex flex-wrap gap-2" role="group" aria-label="Filter by stage">
            {stageFilters.map((option) => (
              <button
                key={option.id}
                type="button"
                onClick={() => setStage(option.id)}
                aria-pressed={stage === option.id}
                className={cn(
                  "rounded-full border px-3 py-1.5 text-xs font-semibold transition",
                  stage === option.id
                    ? "border-orbit-500/60 bg-orbit-500/15 text-orbit-200"
                    : "border-white/10 bg-white/3 text-slate-400 hover:border-white/25 hover:text-slate-200",
                )}
              >
                {option.label}
              </button>
            ))}
          </div>
        </div>

        <div className="mt-5">
          {loading && !data ? (
            <LoadingBlock label="Loading candidates" />
          ) : error && !data ? (
            <ErrorBlock error={error} onRetry={reload} title="We could not load your talent pool" />
          ) : candidates.length === 0 ? (
            <EmptyState
              icon={<SearchX className="h-5 w-5" aria-hidden="true" />}
              title={pool.length === 0 ? "No applications yet" : "No candidates match"}
              description={
                pool.length === 0
                  ? "When candidates apply to your listings they will appear here."
                  : "Adjust the search term or clear the stage filter to see the full pool."
              }
              action={
                <button
                  type="button"
                  onClick={() => {
                    setQuery("");
                    setStage("all");
                  }}
                  className="btn-ghost"
                >
                  Clear search and filters
                </button>
              }
            />
          ) : (
            <ul className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
              {candidates.map((candidate) => {
                const visibleSkills = candidate.skills.slice(0, MAX_VISIBLE_SKILLS);
                const hiddenSkills = candidate.skills.length - visibleSkills.length;
                return (
                  <li
                    key={candidate.application_id}
                    className="rounded-lg border border-white/8 bg-white/2 p-4 transition hover:border-orbit-500/40 hover:bg-white/4"
                  >
                    <div className="flex items-start gap-3">
                      <Avatar
                        name={candidate.name}
                        initials={initialsOf(candidate.name)}
                        size="md"
                      />
                      <div className="min-w-0 flex-1">
                        <div className="flex items-start justify-between gap-2">
                          <h2 className="truncate text-sm font-semibold text-slate-100">
                            {candidate.name}
                          </h2>
                        </div>
                        <p className="mt-0.5 truncate text-xs text-slate-400">{candidate.email}</p>
                        <p className="mt-0.5 text-xs text-slate-500">
                          Applied for {candidate.job_title} · {relativeTime(candidate.applied_at)}
                        </p>
                      </div>
                    </div>

                    <div className="mt-3 flex flex-wrap items-center gap-1.5">
                      {visibleSkills.map((skill) => (
                        <Badge key={skill.name} tone="violet">
                          {skill.name}
                        </Badge>
                      ))}
                      {hiddenSkills > 0 ? (
                        <Badge tone="slate">+{hiddenSkills}</Badge>
                      ) : null}
                      {candidate.skills.length === 0 ? (
                        <span className="text-xs text-slate-500">No skills on file yet.</span>
                      ) : null}
                    </div>

                    <div className="mt-3 flex items-center justify-between border-t border-white/6 pt-3">
                      <StageBadge stage={candidate.status} />
                      <span className="inline-flex items-center gap-1.5 text-xs text-slate-500">
                        <Users className="h-3.5 w-3.5" aria-hidden="true" />
                        {candidate.status === "rejected" ? "Archived" : "Active"}
                      </span>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      </Panel>
    </div>
  );
}
