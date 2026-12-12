import { useMemo, useState } from "react";
import { Search, SearchX, Users } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge, MatchScore, StageBadge } from "../../components/ui/Badge";
import DemoBanner from "../../components/ui/DemoBanner";
import EmptyState from "../../components/ui/EmptyState";
import Avatar from "../../components/ui/Avatar";
import { cn } from "../../lib/cn";
import { candidatePool, type ApplicationStage } from "../../data/demo";
import { relativeTime } from "../../lib/format";

type StageFilter = "all" | ApplicationStage;

const stageFilters: Array<{ id: StageFilter; label: string }> = [
  { id: "all", label: "All stages" },
  { id: "applied", label: "Applied" },
  { id: "screening", label: "Screening" },
  { id: "interview", label: "Interview" },
  { id: "offer", label: "Offer" },
  { id: "rejected", label: "Not progressing" },
];

export default function CandidatesPage() {
  const [query, setQuery] = useState("");
  const [stage, setStage] = useState<StageFilter>("all");

  const candidates = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return candidatePool.filter((candidate) => {
      if (stage !== "all" && candidate.stage !== stage) return false;
      if (!needle) return true;
      return (
        candidate.name.toLowerCase().includes(needle) ||
        candidate.position.toLowerCase().includes(needle) ||
        candidate.location.toLowerCase().includes(needle) ||
        candidate.topSkills.some((skill) => skill.toLowerCase().includes(needle))
      );
    });
  }, [query, stage]);

  return (
    <div className="space-y-6">
      <header>
        <h1 className="text-2xl font-bold">Candidates</h1>
        <p className="mt-1 text-sm text-slate-400">
          {candidatePool.length} candidates in the demo talent pool.
        </p>
      </header>

      <DemoBanner note="Candidate records are sample data; the candidates API lands in Phase 3." />

      <Panel>
        <PanelHeader
          title="Talent pool"
          description="Search by name, role, location or skill."
          action={<Badge tone="slate">{candidates.length} of {candidatePool.length}</Badge>}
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
              placeholder="Try “Go”, “Berlin” or “Aisha”…"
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
          {candidates.length === 0 ? (
            <EmptyState
              icon={<SearchX className="h-5 w-5" aria-hidden="true" />}
              title="No candidates match"
              description="Adjust the search term or clear the stage filter to see the full pool."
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
              {candidates.map((candidate) => (
                <li
                  key={candidate.id}
                  className="rounded-lg border border-white/8 bg-white/2 p-4 transition hover:border-orbit-500/40 hover:bg-white/4"
                >
                  <div className="flex items-start gap-3">
                    <Avatar name={candidate.name} initials={candidate.initials} size="md" />
                    <div className="min-w-0 flex-1">
                      <div className="flex items-start justify-between gap-2">
                        <h2 className="truncate text-sm font-semibold text-slate-100">
                          {candidate.name}
                        </h2>
                        <MatchScore score={candidate.matchScore} />
                      </div>
                      <p className="mt-0.5 truncate text-xs text-slate-400">{candidate.position}</p>
                      <p className="mt-0.5 text-xs text-slate-500">
                        {candidate.location} · applied {relativeTime(candidate.appliedAt)}
                      </p>
                    </div>
                  </div>

                  <div className="mt-3 flex flex-wrap items-center gap-1.5">
                    {candidate.topSkills.map((skill) => (
                      <Badge key={skill} tone="violet">
                        {skill}
                      </Badge>
                    ))}
                  </div>

                  <div className="mt-3 flex items-center justify-between border-t border-white/6 pt-3">
                    <StageBadge stage={candidate.stage} />
                    <span className="inline-flex items-center gap-1.5 text-xs text-slate-500">
                      <Users className="h-3.5 w-3.5" aria-hidden="true" />
                      {candidate.stage === "rejected" ? "Archived" : "Active"}
                    </span>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>
      </Panel>
    </div>
  );
}
