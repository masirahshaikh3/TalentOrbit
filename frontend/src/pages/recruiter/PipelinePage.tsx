import { Link } from "react-router-dom";
import { ArrowRight, Timer, TrendingUp, Users } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge } from "../../components/ui/Badge";
import ProgressBar from "../../components/ui/ProgressBar";
import DemoBanner from "../../components/ui/DemoBanner";
import Avatar from "../../components/ui/Avatar";
import { candidatePool, pipelineStages } from "../../data/demo";

const qualityMetrics = [
  { label: "Average time to hire", value: "18 days", hint: "Target: 21 days", tone: "emerald" as const },
  { label: "Offer acceptance rate", value: "60%", hint: "3 of 5 offers accepted", tone: "violet" as const },
  { label: "Interview show-up rate", value: "93%", hint: "Last 30 days", tone: "sky" as const },
];

export default function PipelinePage() {
  const maxCount = Math.max(...pipelineStages.map((stage) => stage.count));

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold">Recruitment pipeline</h1>
          <p className="mt-1 text-sm text-slate-400">
            Every open role, aggregated from sourced to hired.
          </p>
        </div>
        <Link to="/recruiter/candidates" className="btn-primary">
          Browse candidates
          <ArrowRight className="h-4 w-4" aria-hidden="true" />
        </Link>
      </header>

      <DemoBanner note="Pipeline counts are sample data; live pipelines arrive with the domain API in Phase 3." />

      {/* ------------------------------------------------------------- funnel */}
      <Panel>
        <PanelHeader
          title="Pipeline funnel"
          description="Candidates per stage with stage-to-stage conversion."
          action={<Badge tone="slate">64 in pipeline</Badge>}
        />
        <ol className="space-y-5">
          {pipelineStages.map((stage, index) => (
            <li key={stage.id}>
              <div className="mb-2 flex flex-wrap items-center justify-between gap-2 text-sm">
                <span className="flex items-center gap-2.5">
                  <span className="w-6 text-center text-xs font-bold text-slate-500">
                    {index + 1}
                  </span>
                  <span className="font-medium text-slate-200">{stage.label}</span>
                  {stage.conversion !== undefined ? (
                    <Badge tone={stage.conversion >= 60 ? "emerald" : "amber"}>
                      {stage.conversion}% conversion
                    </Badge>
                  ) : (
                    <Badge tone="sky">Entry point</Badge>
                  )}
                </span>
                <span className="flex items-center gap-2 text-slate-400">
                  <Users className="h-3.5 w-3.5" aria-hidden="true" />
                  <span className="font-semibold tabular-nums text-slate-100">{stage.count}</span>
                </span>
              </div>
              <ProgressBar
                value={stage.count}
                max={maxCount}
                label={`${stage.label}: ${stage.count} candidates`}
                tone={
                  stage.id === "hired"
                    ? "emerald"
                    : stage.id === "offer"
                      ? "amber"
                      : stage.id === "sourced"
                        ? "sky"
                        : "violet"
                }
                className="h-2.5"
              />
            </li>
          ))}
        </ol>
      </Panel>

      <div className="grid gap-5 lg:grid-cols-3">
        {/* --------------------------------------------------- stage details */}
        <div className="lg:col-span-2">
          <Panel>
            <PanelHeader
              title="Who sits where"
              description="Sample candidates mapped onto the funnel stages."
            />
            <div className="grid gap-4 sm:grid-cols-2">
              {pipelineStages.map((stage) => {
                const people = candidatePool.filter((person) => person.stage === stage.id);
                return (
                  <div
                    key={stage.id}
                    className="rounded-lg border border-white/8 bg-white/2 p-4"
                  >
                    <div className="flex items-center justify-between">
                      <h3 className="text-sm font-semibold text-slate-100">{stage.label}</h3>
                      <span className="text-lg font-bold tabular-nums text-orbit-300">
                        {stage.count}
                      </span>
                    </div>
                    {people.length > 0 ? (
                      <ul className="mt-3 space-y-2.5">
                        {people.map((person) => (
                          <li key={person.id} className="flex items-center gap-2.5">
                            <Avatar name={person.name} initials={person.initials} size="sm" />
                            <span className="min-w-0">
                              <span className="block truncate text-sm text-slate-300">
                                {person.name}
                              </span>
                              <span className="block truncate text-xs text-slate-500">
                                {person.position}
                              </span>
                            </span>
                          </li>
                        ))}
                      </ul>
                    ) : (
                      <p className="mt-3 text-xs text-slate-500">
                        No sample candidates in this stage yet.
                      </p>
                    )}
                  </div>
                );
              })}
            </div>
          </Panel>
        </div>

        {/* ------------------------------------------------------ quality KPIs */}
        <div className="space-y-5">
          <Panel>
            <PanelHeader title="Pipeline health" description="Rolling 30-day quality metrics." />
            <ul className="space-y-4">
              {qualityMetrics.map((metric) => (
                <li key={metric.label} className="rounded-lg border border-white/8 bg-white/2 p-4">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                      {metric.label}
                    </span>
                    <TrendingUp
                      className="h-4 w-4 text-emerald-400"
                      aria-hidden="true"
                    />
                  </div>
                  <p className="mt-1.5 text-2xl font-bold text-slate-50">{metric.value}</p>
                  <p className="mt-0.5 text-xs text-slate-500">{metric.hint}</p>
                </li>
              ))}
            </ul>
          </Panel>

          <Panel className="bg-gradient-to-br from-orbit-600/12 to-ink-900">
            <div className="flex items-start gap-3">
              <Timer className="mt-0.5 h-5 w-5 shrink-0 text-orbit-300" aria-hidden="true" />
              <div>
                <h3 className="text-sm font-semibold text-slate-50">Bottleneck alert</h3>
                <p className="mt-1 text-sm leading-relaxed text-slate-400">
                  Screening → Interview converts at 78%, but only 18 of 42 applied candidates ever
                  reach screening. Automating first-pass CV review is the top Phase 3 candidate.
                </p>
              </div>
            </div>
          </Panel>
        </div>
      </div>
    </div>
  );
}
