import { Link } from "react-router-dom";
import {
  ArrowRight,
  Briefcase,
  CalendarClock,
  ClipboardCheck,
  GitBranch,
  Inbox,
  Sparkles,
  Users,
} from "lucide-react";
import StatCard from "../../components/ui/StatCard";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { StageBadge, Badge } from "../../components/ui/Badge";
import ProgressBar from "../../components/ui/ProgressBar";
import Avatar from "../../components/ui/Avatar";
import EmptyState from "../../components/ui/EmptyState";
import { ErrorBlock, LoadingBlock } from "../../components/ui/AsyncStates";
import { useAuth } from "../../lib/auth";
import { useAsync } from "../../lib/useAsync";
import { fetchRecruiterDashboard, type ActivityEvent, type StageCount } from "../../lib/api";
import { initialsOf, relativeTime } from "../../lib/format";

const statIcons = [Briefcase, Users, ClipboardCheck, CalendarClock];
const statAccents = ["violet", "sky", "emerald", "amber"] as const;

const activityIcon: Record<string, string> = {
  applied: "bg-sky-400/15 text-sky-300",
  status_changed: "bg-orbit-500/15 text-orbit-300",
  system: "bg-white/6 text-slate-400",
};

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

function activitySentence(event: ActivityEvent): { actor: string; action: string; target: string } {
  if (event.kind === "applied") {
    return {
      actor: event.actor_name,
      action: "applied to",
      target: event.job_title,
    };
  }
  return {
    actor: event.actor_name,
    action: `moved ${event.candidate_name || "a candidate"} to ${stageLabel(event.to_status)} on`,
    target: event.job_title,
  };
}

export default function RecruiterDashboard() {
  const { user } = useAuth();
  const { data, error, reload } = useAsync(() => fetchRecruiterDashboard(), []);

  const name = user?.full_name ?? "Recruiter";
  const today = new Date().toLocaleDateString("en-GB", {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
  });

  const header = (
    <header className="flex flex-wrap items-end justify-between gap-4">
      <div className="flex items-center gap-4">
        <Avatar name={name} initials={initialsOf(name)} size="lg" />
        <div>
          <h1 className="text-2xl font-bold">Good morning, {name.split(" ")[0]}</h1>
          <p className="mt-0.5 text-sm text-slate-400">{user?.email ?? "Your hiring workspace"}</p>
          <p className="mt-0.5 text-xs text-slate-500">{today}</p>
        </div>
      </div>
      <Link to="/recruiter/pipeline" className="btn-primary">
        Review pipeline
        <ArrowRight className="h-4 w-4" aria-hidden="true" />
      </Link>
    </header>
  );

  if (!data) {
    return (
      <div className="space-y-6">
        {header}
        {error ? (
          <ErrorBlock error={error} onRetry={reload} title="We could not load your dashboard" />
        ) : (
          <LoadingBlock label="Loading dashboard" />
        )}
      </div>
    );
  }

  const { counts, stages, recent_applicants, recent_activity } = data;
  const maxPipeline = Math.max(1, ...stages.map((stage) => stage.count));
  const offerCount = stages.find((stage) => stage.stage === "offer")?.count ?? 0;

  const stats = [
    {
      label: "Open jobs",
      value: counts.open_jobs,
      hint: `of ${counts.total_jobs} listings`,
    },
    {
      label: "Candidates",
      value: counts.active_candidates,
      hint: "unique in recent applications",
    },
    {
      label: "Applications",
      value: counts.total_applicants,
      hint: "across all your listings",
    },
    {
      label: "Drafts",
      value: counts.draft_jobs,
      hint: "not published yet",
    },
  ];

  return (
    <div className="space-y-6">
      {header}

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {stats.map((stat, index) => {
          const Icon = statIcons[index];
          return (
            <StatCard
              key={stat.label}
              label={stat.label}
              value={stat.value}
              hint={stat.hint}
              icon={<Icon className="h-5 w-5" aria-hidden="true" />}
              accent={statAccents[index]}
            />
          );
        })}
      </div>

      <div className="grid gap-5 xl:grid-cols-3">
        <div className="space-y-5 xl:col-span-2">
          {/* ------------------------------------------------ recent applicants */}
          <Panel>
            <PanelHeader
              title="Recent applicants"
              description="Newest submissions across all open jobs."
              action={
                <Link
                  to="/recruiter/candidates"
                  className="inline-flex items-center gap-1 text-sm font-semibold text-orbit-400 transition hover:text-orbit-300"
                >
                  View all
                  <ArrowRight className="h-4 w-4" aria-hidden="true" />
                </Link>
              }
            />
            {recent_applicants.length === 0 ? (
              <EmptyState
                icon={<Inbox className="h-5 w-5" aria-hidden="true" />}
                title="No applications yet"
                description="Publish a job listing and applications will show up here as they arrive."
                action={
                  <Link to="/recruiter/jobs" className="btn-ghost">
                    Manage job listings
                  </Link>
                }
              />
            ) : (
              <div className="-mx-5 overflow-x-auto px-5">
                <table className="w-full min-w-[40rem] text-sm">
                  <thead>
                    <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                      <th scope="col" className="pb-3 font-semibold">Candidate</th>
                      <th scope="col" className="pb-3 font-semibold">Applied for</th>
                      <th scope="col" className="pb-3 font-semibold">Received</th>
                      <th scope="col" className="pb-3 font-semibold">Stage</th>
                      <th scope="col" className="pb-3 text-right font-semibold">CV</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-white/6">
                    {recent_applicants.map((applicant) => (
                      <tr key={applicant.id} className="transition hover:bg-white/2">
                        <td className="py-3.5">
                          <span className="flex items-center gap-3">
                            <Avatar
                              name={applicant.candidate_name}
                              initials={initialsOf(applicant.candidate_name)}
                              size="sm"
                            />
                            <span>
                              <span className="block font-medium text-slate-100">
                                {applicant.candidate_name}
                              </span>
                              <span className="block text-xs text-slate-500">
                                {applicant.candidate_email}
                              </span>
                            </span>
                          </span>
                        </td>
                        <td className="py-3.5 text-slate-400">{applicant.job_title}</td>
                        <td className="py-3.5 text-slate-500">
                          {relativeTime(applicant.applied_at)}
                        </td>
                        <td className="py-3.5">
                          <StageBadge stage={applicant.status} />
                        </td>
                        <td className="py-3.5 text-right text-slate-500">
                          {applicant.cv_name || "—"}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </Panel>

          {/* ------------------------------------------- recruitment activity */}
          <Panel>
            <PanelHeader
              title="Recent recruitment activity"
              description="What happened across your hiring pipeline."
            />
            {recent_activity.length === 0 ? (
              <p className="text-sm text-slate-500">
                No activity yet. Applications and stage changes will appear here.
              </p>
            ) : (
              <ol className="space-y-4">
                {recent_activity.map((event, index) => {
                  const sentence = activitySentence(event);
                  return (
                    <li key={`${event.created_at}-${index}`} className="flex items-start gap-3.5">
                      <span
                        aria-hidden="true"
                        className={`mt-0.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full ${
                          activityIcon[event.kind] ?? activityIcon.system
                        }`}
                      >
                        <Inbox className="h-4 w-4" />
                      </span>
                      <div className="min-w-0 flex-1">
                        <p className="text-sm text-slate-300">
                          <span className="font-semibold text-slate-100">{sentence.actor}</span>{" "}
                          {sentence.action}{" "}
                          <span className="font-medium text-orbit-300">{sentence.target}</span>
                        </p>
                        <p className="mt-0.5 text-xs text-slate-500">
                          {relativeTime(event.created_at)}
                        </p>
                      </div>
                    </li>
                  );
                })}
              </ol>
            )}
          </Panel>
        </div>

        {/* -------------------------------------------------- pipeline panel */}
        <div className="space-y-5">
          <Panel>
            <PanelHeader
              title="Pipeline overview"
              description="Candidates per stage, all open jobs."
              action={
                <Link to="/recruiter/pipeline" aria-label="Open full pipeline">
                  <GitBranch className="h-4 w-4 text-orbit-400" aria-hidden="true" />
                </Link>
              }
            />
            {stages.length === 0 ? (
              <p className="text-sm text-slate-500">
                The funnel fills in as soon as candidates apply.
              </p>
            ) : (
              <ul className="space-y-4">
                {stages.map((stage: StageCount) => (
                  <li key={stage.stage}>
                    <div className="mb-1.5 flex items-center justify-between text-sm">
                      <span className="text-slate-300">{stageLabel(stage.stage)}</span>
                      <span className="flex items-center gap-2">
                        {stage.conversion != null ? (
                          <Badge tone="slate">{stage.conversion}% in</Badge>
                        ) : stage.stage === "applied" ? (
                          <Badge tone="slate">Entry point</Badge>
                        ) : null}
                        <span className="font-semibold tabular-nums text-slate-100">
                          {stage.count}
                        </span>
                      </span>
                    </div>
                    <ProgressBar
                      value={stage.count}
                      max={maxPipeline}
                      label={`${stageLabel(stage.stage)} count`}
                      tone={stageTone[stage.stage] ?? "violet"}
                    />
                  </li>
                ))}
              </ul>
            )}
            <Link to="/recruiter/pipeline" className="btn-ghost mt-5 w-full">
              Open pipeline board
              <ArrowRight className="h-4 w-4" aria-hidden="true" />
            </Link>
          </Panel>

          <Panel className="bg-gradient-to-br from-halo-500/12 to-ink-900">
            <div className="flex items-start gap-3">
              <Sparkles className="mt-0.5 h-5 w-5 shrink-0 text-halo-400" aria-hidden="true" />
              <div>
                <h3 className="text-sm font-semibold text-slate-50">Offers out</h3>
                <p className="mt-1 text-sm leading-relaxed text-slate-400">
                  {offerCount === 0
                    ? `No offers are out yet — ${counts.total_applicants} application${
                        counts.total_applicants === 1 ? "" : "s"
                      } sit in the pipeline waiting for a decision.`
                    : `${offerCount} candidate${offerCount === 1 ? "" : "s"} currently ${
                        offerCount === 1 ? "holds" : "hold"
                      } an offer, out of ${counts.total_applicants} in the pipeline.`}
                </p>
              </div>
            </div>
          </Panel>
        </div>
      </div>
    </div>
  );
}
