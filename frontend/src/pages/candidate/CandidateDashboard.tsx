import { Link } from "react-router-dom";
import {
  ArrowRight,
  Briefcase,
  CalendarCheck,
  FileText,
  Sparkles,
  Target,
  TrendingUp,
} from "lucide-react";
import StatCard from "../../components/ui/StatCard";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { MatchScore, StageBadge } from "../../components/ui/Badge";
import ProgressBar from "../../components/ui/ProgressBar";
import DemoBanner from "../../components/ui/DemoBanner";
import Avatar from "../../components/ui/Avatar";
import {
  candidateProfile,
  candidateStats,
  profileChecklist,
  recentApplications,
  recommendedJobs,
  skillOverview,
} from "../../data/demo";
import { formatDate, relativeTime } from "../../lib/format";

const statIcons = [FileText, CalendarCheck, Target];

export default function CandidateDashboard() {
  const completedChecks = profileChecklist.filter((item) => item.done).length;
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
          <Avatar name={candidateProfile.name} initials={candidateProfile.initials} size="lg" />
          <div>
            <h1 className="text-2xl font-bold">Good morning, {candidateProfile.name.split(" ")[0]}</h1>
            <p className="mt-0.5 text-sm text-slate-400">
              {candidateProfile.headline} · {candidateProfile.location}
            </p>
            <p className="mt-0.5 text-xs text-slate-500">{today}</p>
          </div>
        </div>
        <Link to="/candidate/jobs" className="btn-primary">
          Browse recommended jobs
          <ArrowRight className="h-4 w-4" aria-hidden="true" />
        </Link>
      </header>

      <DemoBanner />

      {/* --------------------------------------------------------- overview */}
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {candidateStats.map((stat, index) => {
          const Icon = statIcons[index];
          return (
            <StatCard
              key={stat.id}
              label={stat.label}
              value={stat.value}
              hint={stat.delta}
              icon={<Icon className="h-5 w-5" aria-hidden="true" />}
              accent={index === 0 ? "violet" : index === 1 ? "amber" : "sky"}
            />
          );
        })}
        <StatCard
          label="Profile completion"
          value={`${candidateProfile.profileCompletion}%`}
          hint={`${completedChecks} of ${profileChecklist.length} steps done`}
          icon={<TrendingUp className="h-5 w-5" aria-hidden="true" />}
          accent="emerald"
        />
      </div>

      <div className="grid gap-5 xl:grid-cols-3">
        <div className="space-y-5 xl:col-span-2">
          {/* -------------------------------------------- recent applications */}
          <Panel>
            <PanelHeader
              title="Recent applications"
              description="Your latest submissions and where they stand."
              action={
                <Link
                  to="/candidate/applications"
                  className="inline-flex items-center gap-1 text-sm font-semibold text-orbit-400 transition hover:text-orbit-300"
                >
                  View all
                  <ArrowRight className="h-4 w-4" aria-hidden="true" />
                </Link>
              }
            />
            <div className="-mx-5 overflow-x-auto px-5">
              <table className="w-full min-w-[36rem] text-sm">
                <thead>
                  <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                    <th scope="col" className="pb-3 font-semibold">Company</th>
                    <th scope="col" className="pb-3 font-semibold">Position</th>
                    <th scope="col" className="pb-3 font-semibold">Applied</th>
                    <th scope="col" className="pb-3 font-semibold">Stage</th>
                    <th scope="col" className="pb-3 text-right font-semibold">Match</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-white/6">
                  {recentApplications.slice(0, 5).map((app) => (
                    <tr key={app.id} className="transition hover:bg-white/2">
                      <td className="py-3 font-medium text-slate-100">{app.company}</td>
                      <td className="py-3 text-slate-400">{app.position}</td>
                      <td className="py-3 text-slate-500" title={formatDate(app.appliedAt)}>
                        {relativeTime(app.appliedAt)}
                      </td>
                      <td className="py-3">
                        <StageBadge stage={app.stage} />
                      </td>
                      <td className="py-3 text-right">
                        <MatchScore score={app.matchScore} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Panel>

          {/* -------------------------------------------- recommended jobs */}
          <Panel>
            <PanelHeader
              title="Recommended jobs"
              description="Ranked by your skills and preferences."
              action={
                <Link
                  to="/candidate/jobs"
                  className="inline-flex items-center gap-1 text-sm font-semibold text-orbit-400 transition hover:text-orbit-300"
                >
                  View all
                  <ArrowRight className="h-4 w-4" aria-hidden="true" />
                </Link>
              }
            />
            <ul className="space-y-3">
              {recommendedJobs.slice(0, 3).map((job) => (
                <li key={job.id}>
                  <Link
                    to={`/candidate/jobs/${job.id}`}
                    className="group flex items-center gap-4 rounded-lg border border-white/8 bg-white/2 px-4 py-3.5 transition hover:border-orbit-500/40 hover:bg-white/4"
                  >
                    <span className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-gradient-to-br from-orbit-600/70 to-ink-800 text-[11px] font-bold text-orbit-200 ring-1 ring-white/10">
                      {job.companyInitials}
                    </span>
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-sm font-semibold text-slate-100">
                        {job.title}
                      </span>
                      <span className="block truncate text-xs text-slate-500">
                        {job.company} · {job.location} · {job.workMode}
                      </span>
                    </span>
                    <MatchScore score={job.matchScore} />
                    <ArrowRight
                      className="hidden h-4 w-4 text-slate-600 transition group-hover:translate-x-0.5 group-hover:text-orbit-300 sm:block"
                      aria-hidden="true"
                    />
                  </Link>
                </li>
              ))}
            </ul>
          </Panel>
        </div>

        {/* -------------------------------------------------- right column */}
        <div className="space-y-5">
          <Panel>
            <PanelHeader
              title="Profile completion"
              description="Complete profiles get more recruiter views."
            />
            <div className="flex items-baseline justify-between">
              <span className="text-3xl font-bold text-slate-50">
                {candidateProfile.profileCompletion}%
              </span>
              <span className="text-xs text-slate-500">
                {completedChecks}/{profileChecklist.length} steps
              </span>
            </div>
            <ProgressBar
              value={candidateProfile.profileCompletion}
              label="Profile completion"
              className="mt-3"
            />
            <ul className="mt-4 space-y-2.5">
              {profileChecklist.slice(0, 4).map((item) => (
                <li key={item.id} className="flex items-start gap-2.5 text-sm">
                  <span
                    aria-hidden="true"
                    className={`mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full ${
                      item.done ? "bg-emerald-400" : "bg-amber-400"
                    }`}
                  />
                  <span className={item.done ? "text-slate-400" : "text-slate-200"}>
                    {item.label}
                    {!item.done ? (
                      <span className="block text-xs text-slate-500">{item.detail}</span>
                    ) : null}
                  </span>
                </li>
              ))}
            </ul>
            <Link to="/candidate/profile" className="btn-ghost mt-4 w-full">
              Finish my profile
              <ArrowRight className="h-4 w-4" aria-hidden="true" />
            </Link>
          </Panel>

          <Panel>
            <PanelHeader
              title="Skill overview"
              description="Proficiency across your top skills."
              action={<Sparkles className="h-4 w-4 text-orbit-400" aria-hidden="true" />}
            />
            <ul className="space-y-3.5">
              {skillOverview.slice(0, 5).map((skill) => (
                <li key={skill.name}>
                  <div className="mb-1.5 flex items-center justify-between text-sm">
                    <span className="text-slate-300">{skill.name}</span>
                    <span className="text-xs text-slate-500">
                      {skill.proficiency}% · {skill.demand} demand
                    </span>
                  </div>
                  <ProgressBar
                    value={skill.proficiency}
                    label={`${skill.name} proficiency`}
                    tone={skill.proficiency >= 85 ? "violet" : skill.proficiency >= 70 ? "sky" : "amber"}
                  />
                </li>
              ))}
            </ul>
            <Link
              to="/candidate/profile"
              className="mt-4 inline-flex items-center gap-1 text-sm font-semibold text-orbit-400 transition hover:text-orbit-300"
            >
              Manage skills
              <ArrowRight className="h-4 w-4" aria-hidden="true" />
            </Link>
          </Panel>

          <Panel className="bg-gradient-to-br from-orbit-600/15 to-ink-900">
            <div className="flex items-start gap-3">
              <Briefcase className="mt-0.5 h-5 w-5 shrink-0 text-orbit-300" aria-hidden="true" />
              <div>
                <h3 className="text-sm font-semibold text-slate-50">Job search tip</h3>
                <p className="mt-1 text-sm leading-relaxed text-slate-400">
                  Profiles with a portfolio link receive up to 2× more recruiter views. Yours is
                  still missing.
                </p>
              </div>
            </div>
          </Panel>
        </div>
      </div>
    </div>
  );
}
