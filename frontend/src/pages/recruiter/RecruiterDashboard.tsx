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
import { MatchScore, StageBadge, Badge } from "../../components/ui/Badge";
import ProgressBar from "../../components/ui/ProgressBar";
import DemoBanner from "../../components/ui/DemoBanner";
import Avatar from "../../components/ui/Avatar";
import {
  pipelineStages,
  recentActivity,
  recentApplicants,
  recruiterProfile,
  recruiterStats,
} from "../../data/demo";
import { relativeTime } from "../../lib/format";

const statIcons = [Briefcase, Users, CalendarClock, ClipboardCheck];
const statAccents = ["violet", "sky", "amber", "emerald"] as const;

const activityIcon: Record<string, string> = {
  application: "bg-sky-400/15 text-sky-300",
  stage: "bg-orbit-500/15 text-orbit-300",
  job: "bg-emerald-400/15 text-emerald-300",
  offer: "bg-amber-400/15 text-amber-300",
  interview: "bg-cyan-400/15 text-cyan-300",
  system: "bg-white/6 text-slate-400",
};

export default function RecruiterDashboard() {
  const maxPipeline = Math.max(...pipelineStages.map((stage) => stage.count));
  const today = new Date().toLocaleDateString("en-GB", {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
  });

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div className="flex items-center gap-4">
          <Avatar name={recruiterProfile.name} initials={recruiterProfile.initials} size="lg" />
          <div>
            <h1 className="text-2xl font-bold">
              Good morning, {recruiterProfile.name.split(" ")[0]}
            </h1>
            <p className="mt-0.5 text-sm text-slate-400">
              {recruiterProfile.headline} · {recruiterProfile.company}
            </p>
            <p className="mt-0.5 text-xs text-slate-500">{today}</p>
          </div>
        </div>
        <Link to="/recruiter/pipeline" className="btn-primary">
          Review pipeline
          <ArrowRight className="h-4 w-4" aria-hidden="true" />
        </Link>
      </header>

      <DemoBanner />

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {recruiterStats.map((stat, index) => {
          const Icon = statIcons[index];
          return (
            <StatCard
              key={stat.id}
              label={stat.label}
              value={stat.value}
              hint={stat.delta}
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
            <div className="-mx-5 overflow-x-auto px-5">
              <table className="w-full min-w-[40rem] text-sm">
                <thead>
                  <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                    <th scope="col" className="pb-3 font-semibold">Candidate</th>
                    <th scope="col" className="pb-3 font-semibold">Applied for</th>
                    <th scope="col" className="pb-3 font-semibold">Received</th>
                    <th scope="col" className="pb-3 font-semibold">Stage</th>
                    <th scope="col" className="pb-3 text-right font-semibold">Match</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-white/6">
                  {recentApplicants.map((applicant) => (
                    <tr key={applicant.id} className="transition hover:bg-white/2">
                      <td className="py-3.5">
                        <span className="flex items-center gap-3">
                          <Avatar name={applicant.name} initials={applicant.initials} size="sm" />
                          <span>
                            <span className="block font-medium text-slate-100">{applicant.name}</span>
                            <span className="block text-xs text-slate-500">{applicant.location}</span>
                          </span>
                        </span>
                      </td>
                      <td className="py-3.5 text-slate-400">{applicant.position}</td>
                      <td className="py-3.5 text-slate-500">{relativeTime(applicant.appliedAt)}</td>
                      <td className="py-3.5">
                        <StageBadge stage={applicant.stage} />
                      </td>
                      <td className="py-3.5 text-right">
                        <MatchScore score={applicant.matchScore} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Panel>

          {/* ------------------------------------------- recruitment activity */}
          <Panel>
            <PanelHeader
              title="Recent recruitment activity"
              description="What happened across your hiring pipeline."
            />
            <ol className="space-y-4">
              {recentActivity.map((event) => (
                <li key={event.id} className="flex items-start gap-3.5">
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
                      <span className="font-semibold text-slate-100">{event.actor}</span>{" "}
                      {event.action}{" "}
                      <span className="font-medium text-orbit-300">{event.target}</span>
                    </p>
                    <p className="mt-0.5 text-xs text-slate-500">{relativeTime(event.at)}</p>
                  </div>
                </li>
              ))}
            </ol>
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
            <ul className="space-y-4">
              {pipelineStages.map((stage) => (
                <li key={stage.id}>
                  <div className="mb-1.5 flex items-center justify-between text-sm">
                    <span className="text-slate-300">{stage.label}</span>
                    <span className="flex items-center gap-2">
                      {stage.conversion !== undefined ? (
                        <Badge tone="slate">{stage.conversion}% in</Badge>
                      ) : null}
                      <span className="font-semibold tabular-nums text-slate-100">{stage.count}</span>
                    </span>
                  </div>
                  <ProgressBar
                    value={stage.count}
                    max={maxPipeline}
                    label={`${stage.label} count`}
                    tone={
                      stage.id === "hired"
                        ? "emerald"
                        : stage.id === "offer"
                          ? "amber"
                          : stage.id === "sourced"
                            ? "sky"
                            : "violet"
                    }
                  />
                </li>
              ))}
            </ul>
            <Link to="/recruiter/pipeline" className="btn-ghost mt-5 w-full">
              Open pipeline board
              <ArrowRight className="h-4 w-4" aria-hidden="true" />
            </Link>
          </Panel>

          <Panel className="bg-gradient-to-br from-halo-500/12 to-ink-900">
            <div className="flex items-start gap-3">
              <Sparkles className="mt-0.5 h-5 w-5 shrink-0 text-halo-400" aria-hidden="true" />
              <div>
                <h3 className="text-sm font-semibold text-slate-50">Review backlog</h3>
                <p className="mt-1 text-sm leading-relaxed text-slate-400">
                  12 candidate reviews are waiting, the oldest is 2 days old. Clearing them keeps
                  your time-to-hire under target.
                </p>
              </div>
            </div>
          </Panel>
        </div>
      </div>
    </div>
  );
}
