import { Link } from "react-router-dom";
import { ArrowRight, Timer, TrendingUp, Users } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge, StageBadge } from "../../components/ui/Badge";
import ProgressBar from "../../components/ui/ProgressBar";
import Avatar from "../../components/ui/Avatar";
import EmptyState from "../../components/ui/EmptyState";
import { ErrorBlock, LoadingBlock } from "../../components/ui/AsyncStates";
import { useAsync } from "../../lib/useAsync";
import { fetchApplications, fetchPipeline, type Application, type StageCount } from "../../lib/api";
import { initialsOf } from "../../lib/format";

const stageTone: Record<string, "violet" | "sky" | "emerald" | "amber" | "rose"> = {
  applied: "violet",
  screening: "sky",
  interview: "emerald",
  offer: "amber",
  rejected: "rose",
};

function stageLabel(stage: string): string {
  if (stage === "rejected") return "Not progressing";
  return stage.charAt(0).toUpperCase() + stage.slice(1);
}

export default function PipelinePage() {
  const { data, error, reload } = useAsync(
    () => Promise.all([fetchPipeline(), fetchApplications()]),
    [],
  );

  const header = (
    <header className="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 className="text-2xl font-bold">Recruitment pipeline</h1>
        <p className="mt-1 text-sm text-slate-400">
          Every listing you own, aggregated across all five stages.
        </p>
      </div>
      <Link to="/recruiter/candidates" className="btn-primary">
        Browse candidates
        <ArrowRight className="h-4 w-4" aria-hidden="true" />
      </Link>
    </header>
  );

  if (!data) {
    return (
      <div className="space-y-6">
        {header}
        {error ? (
          <ErrorBlock error={error} onRetry={reload} title="We could not load your pipeline" />
        ) : (
          <LoadingBlock label="Loading pipeline" />
        )}
      </div>
    );
  }

  const [pipeline, applicationPayload] = data;
  const stages: StageCount[] = pipeline.stages;
  const applications: Application[] = applicationPayload.applications;
  const total = pipeline.total;
  const maxCount = Math.max(1, ...stages.map((stage) => stage.count));

  const byStage = new Map<string, Application[]>();
  for (const application of applications) {
    const bucket = byStage.get(application.status);
    if (bucket) bucket.push(application);
    else byStage.set(application.status, [application]);
  }

  const stageCount = (stage: string) => stages.find((entry) => entry.stage === stage)?.count ?? 0;
  const stageConversion = (stage: string) =>
    stages.find((entry) => entry.stage === stage)?.conversion ?? null;
  const screeningConversion = stageConversion("screening");

  const health = [
    {
      label: "In interview",
      value: stageCount("interview"),
      hint: "candidates at the interview stage",
      tone: "emerald" as const,
    },
    {
      label: "Offers out",
      value: stageCount("offer"),
      hint: "candidates holding an offer",
      tone: "violet" as const,
    },
    {
      label: "Applied → screening",
      value: screeningConversion == null ? "—" : `${screeningConversion}%`,
      hint:
        screeningConversion == null
          ? "no screening decisions recorded yet"
          : "of applicants moved forward",
      tone: "sky" as const,
    },
  ];

  return (
    <div className="space-y-6">
      {header}

      {/* ------------------------------------------------------------- funnel */}
      <Panel>
        <PanelHeader
          title="Pipeline funnel"
          description="Candidates per stage with stage-to-stage conversion."
          action={<Badge tone="slate">{total} in pipeline</Badge>}
        />
        {stages.length === 0 ? (
          <EmptyState
            icon={<Users className="h-5 w-5" aria-hidden="true" />}
            title="The funnel is empty"
            description="Applications land here as soon as candidates apply to your listings."
            action={
              <Link to="/recruiter/jobs" className="btn-ghost">
                Manage job listings
              </Link>
            }
          />
        ) : (
          <ol className="space-y-5">
            {stages.map((stage, index) => (
              <li key={stage.stage}>
                <div className="mb-2 flex flex-wrap items-center justify-between gap-2 text-sm">
                  <span className="flex items-center gap-2.5">
                    <span className="w-6 text-center text-xs font-bold text-slate-500">
                      {index + 1}
                    </span>
                    <span className="font-medium text-slate-200">{stageLabel(stage.stage)}</span>
                    {stage.conversion != null ? (
                      <Badge tone={stage.conversion >= 60 ? "emerald" : "amber"}>
                        {stage.conversion}% conversion
                      </Badge>
                    ) : index === 0 ? (
                      <Badge tone="sky">Entry point</Badge>
                    ) : null}
                  </span>
                  <span className="flex items-center gap-2 text-slate-400">
                    <Users className="h-3.5 w-3.5" aria-hidden="true" />
                    <span className="font-semibold tabular-nums text-slate-100">{stage.count}</span>
                  </span>
                </div>
                <ProgressBar
                  value={stage.count}
                  max={maxCount}
                  label={`${stageLabel(stage.stage)}: ${stage.count} candidates`}
                  tone={stageTone[stage.stage] ?? "violet"}
                  className="h-2.5"
                />
              </li>
            ))}
          </ol>
        )}
      </Panel>

      <div className="grid gap-5 lg:grid-cols-3">
        {/* --------------------------------------------------- stage details */}
        <div className="lg:col-span-2">
          <Panel>
            <PanelHeader
              title="Who sits where"
              description="Your applications mapped onto the funnel stages."
            />
            <div className="grid gap-4 sm:grid-cols-2">
              {stages.map((stage) => {
                const people = byStage.get(stage.stage) ?? [];
                return (
                  <div
                    key={stage.stage}
                    className="rounded-lg border border-white/8 bg-white/2 p-4"
                  >
                    <div className="flex items-center justify-between">
                      <h3 className="text-sm font-semibold text-slate-100">
                        {stageLabel(stage.stage)}
                      </h3>
                      <span className="text-lg font-bold tabular-nums text-orbit-300">
                        {stage.count}
                      </span>
                    </div>
                    {people.length > 0 ? (
                      <ul className="mt-3 space-y-2.5">
                        {people.map((person) => (
                          <li key={person.id} className="flex items-center gap-2.5">
                            <Avatar
                              name={person.candidate_name}
                              initials={initialsOf(person.candidate_name)}
                              size="sm"
                            />
                            <span className="min-w-0">
                              <span className="block truncate text-sm text-slate-300">
                                {person.candidate_name}
                              </span>
                              <span className="block truncate text-xs text-slate-500">
                                {person.job_title}
                              </span>
                            </span>
                          </li>
                        ))}
                      </ul>
                    ) : (
                      <p className="mt-3 text-xs text-slate-500">Nobody here yet.</p>
                    )}
                  </div>
                );
              })}
            </div>
          </Panel>
        </div>

        {/* ------------------------------------------------------ health KPIs */}
        <div className="space-y-5">
          <Panel>
            <PanelHeader title="Pipeline health" description="Live counts from your funnel." />
            <ul className="space-y-4">
              {health.map((metric) => (
                <li key={metric.label} className="rounded-lg border border-white/8 bg-white/2 p-4">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
                      {metric.label}
                    </span>
                    <TrendingUp className="h-4 w-4 text-emerald-400" aria-hidden="true" />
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
                <h3 className="text-sm font-semibold text-slate-50">
                  {screeningConversion != null && screeningConversion < 50
                    ? "Screening is the bottleneck"
                    : "Where attention is needed"}
                </h3>
                <p className="mt-1 text-sm leading-relaxed text-slate-400">
                  {total === 0
                    ? "No applications yet — publish a listing to start filling the funnel."
                    : screeningConversion == null
                      ? `${stageCount("applied")} candidates are waiting for a first screening decision.`
                      : `${screeningConversion}% of applicants reach screening, and ${stageCount(
                          "interview",
                        )} are in interviews right now. Move the ones you have seen forward to keep the funnel flowing.`}
                </p>
              </div>
            </div>
          </Panel>
        </div>
      </div>

      {/* --------------------------------------------- raw stage roster */}
      <Panel>
        <PanelHeader
          title="All applications"
          description="Every application with its current stage."
          action={<Badge tone="slate">{applications.length} total</Badge>}
        />
        {applications.length === 0 ? (
          <p className="text-sm text-slate-500">
            No applications yet. They will appear here the moment someone applies.
          </p>
        ) : (
          <ul className="divide-y divide-white/6">
            {applications.map((application) => (
              <li key={application.id} className="flex flex-wrap items-center gap-3 py-3">
                <Avatar
                  name={application.candidate_name}
                  initials={initialsOf(application.candidate_name)}
                  size="sm"
                />
                <span className="min-w-0 flex-1">
                  <span className="block truncate text-sm font-medium text-slate-100">
                    {application.candidate_name}
                  </span>
                  <span className="block truncate text-xs text-slate-500">
                    {application.job_title} · {application.job_company}
                  </span>
                </span>
                <StageBadge stage={application.status} />
              </li>
            ))}
          </ul>
        )}
      </Panel>
    </div>
  );
}
