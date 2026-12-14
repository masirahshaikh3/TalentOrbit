import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import {
  ArrowRight,
  Briefcase,
  CalendarCheck,
  FileText,
  Inbox,
  SearchX,
  Sparkles,
  Target,
  TrendingUp,
} from "lucide-react";
import StatCard from "../../components/ui/StatCard";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { MatchScore, StageBadge } from "../../components/ui/Badge";
import ProgressBar from "../../components/ui/ProgressBar";
import Avatar from "../../components/ui/Avatar";
import EmptyState from "../../components/ui/EmptyState";
import { ErrorBlock, LoadingBlock } from "../../components/ui/AsyncStates";
import { useAuth } from "../../lib/auth";
import { useAsync } from "../../lib/useAsync";
import { fetchCandidateDashboard, fetchProfile } from "../../lib/api";
import { formatDate, formatSalary, initialsOf, relativeTime } from "../../lib/format";

const statIcons = [FileText, CalendarCheck, Target];

export default function CandidateDashboard() {
  const { user } = useAuth();
  const { data, error, loading, reload } = useAsync(
    () => Promise.all([fetchCandidateDashboard(), fetchProfile()]),
    [],
  );

  const dashboard = data ? data[0] : null;
  const profilePayload = data ? data[1] : null;
  const profile = profilePayload ? profilePayload.profile : null;

  const today = new Date().toLocaleDateString("en-GB", {
    weekday: "long",
    day: "numeric",
    month: "long",
    year: "numeric",
  });

  const fullName = user ? user.full_name : "";
  const firstName = fullName.split(" ").filter(Boolean)[0] ?? fullName;
  const email = user ? user.email : "";
  const headline = (profile ? profile.headline : "").trim() || email;
  const location = (profile ? profile.location : "").trim() || email;
  const subLine = headline === location ? headline : `${headline} · ${location}`;

  let body: ReactNode;
  if (loading && !data) {
    body = <LoadingBlock label="Loading your dashboard" />;
  } else if (error && !data) {
    body = <ErrorBlock error={error} onRetry={reload} title="We could not load your dashboard" />;
  } else if (!dashboard || !profilePayload) {
    body = <LoadingBlock label="Loading your dashboard" />;
  } else {
    const counts = dashboard.counts;
    const completion = dashboard.completion;
    const doneSteps = completion.items.filter((item) => item.done).length;
    const recent = dashboard.recent_applications.slice(0, 5);
    const recommended = dashboard.recommended_jobs.slice(0, 3);
    const skills = profilePayload.skills.slice(0, 5);

    const stats = [
      {
        label: "Applications",
        value: counts.applications ?? 0,
        icon: statIcons[0],
        accent: "violet" as const,
      },
      { label: "Interviews", value: counts.interview ?? 0, icon: statIcons[1], accent: "amber" as const },
      { label: "Job matches", value: counts.open_jobs ?? 0, icon: statIcons[2], accent: "sky" as const },
    ];

    body = (
      <>
        {/* --------------------------------------------------------- overview */}
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {stats.map((stat) => {
            const Icon = stat.icon;
            return (
              <StatCard
                key={stat.label}
                label={stat.label}
                value={stat.value}
                icon={<Icon className="h-5 w-5" aria-hidden="true" />}
                accent={stat.accent}
              />
            );
          })}
          <StatCard
            label="Profile completion"
            value={`${completion.percent}%`}
            hint={`${doneSteps} of ${completion.items.length} steps done`}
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
              {recent.length === 0 ? (
                <EmptyState
                  icon={<Inbox className="h-5 w-5" aria-hidden="true" />}
                  title="No applications yet"
                  description="Once you apply to a role it will show up here with its current stage."
                  action={
                    <Link to="/candidate/jobs" className="btn-ghost">
                      Browse jobs
                    </Link>
                  }
                />
              ) : (
                <div className="-mx-5 overflow-x-auto px-5">
                  <table className="w-full min-w-[36rem] text-sm">
                    <thead>
                      <tr className="text-left text-xs uppercase tracking-wide text-slate-500">
                        <th scope="col" className="pb-3 font-semibold">Company</th>
                        <th scope="col" className="pb-3 font-semibold">Position</th>
                        <th scope="col" className="pb-3 font-semibold">Applied</th>
                        <th scope="col" className="pb-3 font-semibold">Stage</th>
                        <th scope="col" className="pb-3 text-right font-semibold">CV</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-white/6">
                      {recent.map((app) => (
                        <tr key={app.id} className="transition hover:bg-white/2">
                          <td className="py-3 font-medium text-slate-100">{app.job_company}</td>
                          <td className="py-3 text-slate-400">{app.job_title}</td>
                          <td className="py-3 text-slate-500" title={formatDate(app.applied_at)}>
                            {relativeTime(app.applied_at)}
                          </td>
                          <td className="py-3">
                            <StageBadge stage={app.status} />
                          </td>
                          <td className="py-3 text-right text-slate-500">{app.cv_name || "—"}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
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
              {recommended.length === 0 ? (
                <EmptyState
                  icon={<SearchX className="h-5 w-5" aria-hidden="true" />}
                  title="No recommendations yet"
                  description="New matches appear as recruiters publish roles that fit your skills."
                  action={
                    <Link to="/candidate/jobs" className="btn-ghost">
                      Browse all jobs
                    </Link>
                  }
                />
              ) : (
                <ul className="space-y-3">
                  {recommended.map((job) => (
                    <li key={job.id}>
                      <Link
                        to={`/candidate/jobs/${job.id}`}
                        className="group flex items-center gap-4 rounded-lg border border-white/8 bg-white/2 px-4 py-3.5 transition hover:border-orbit-500/40 hover:bg-white/4"
                      >
                        <span className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-gradient-to-br from-orbit-600/70 to-ink-800 text-[11px] font-bold text-orbit-200 ring-1 ring-white/10">
                          {initialsOf(job.company)}
                        </span>
                        <span className="min-w-0 flex-1">
                          <span className="block truncate text-sm font-semibold text-slate-100">
                            {job.title}
                          </span>
                          <span className="block truncate text-xs text-slate-500">
                            {job.company} · {job.employment_type} · {job.work_mode}
                          </span>
                          <span className="block truncate text-xs text-slate-500">
                            {formatSalary(job.salary_min, job.salary_max, job.salary_currency) ||
                              "Salary not listed"}
                            {" · "}
                            {relativeTime(job.published_at ?? job.created_at)}
                          </span>
                        </span>
                        {job.match_score !== null ? <MatchScore score={job.match_score} /> : null}
                        <ArrowRight
                          className="hidden h-4 w-4 text-slate-600 transition group-hover:translate-x-0.5 group-hover:text-orbit-300 sm:block"
                          aria-hidden="true"
                        />
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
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
                  {completion.percent}%
                </span>
                <span className="text-xs text-slate-500">
                  {doneSteps}/{completion.items.length} steps
                </span>
              </div>
              <ProgressBar
                value={completion.percent}
                label="Profile completion"
                className="mt-3"
              />
              <ul className="mt-4 space-y-2.5">
                {completion.items.slice(0, 4).map((item) => (
                  <li key={item.key} className="flex items-start gap-2.5 text-sm">
                    <span
                      aria-hidden="true"
                      className={`mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full ${
                        item.done ? "bg-emerald-400" : "bg-amber-400"
                      }`}
                    />
                    <span className={item.done ? "text-slate-400" : "text-slate-200"}>
                      {item.label}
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
              {skills.length === 0 ? (
                <EmptyState
                  icon={<Sparkles className="h-5 w-5" aria-hidden="true" />}
                  title="No skills added yet"
                  description="Add skills on your profile and their proficiency will appear here."
                  action={
                    <Link to="/candidate/profile" className="btn-ghost">
                      Manage skills
                    </Link>
                  }
                />
              ) : (
                <ul className="space-y-3.5">
                  {skills.map((skill) => {
                    const level = skill.proficiency ?? 0;
                    return (
                      <li key={skill.id}>
                        <div className="mb-1.5 flex items-center justify-between text-sm">
                          <span className="text-slate-300">{skill.name}</span>
                          <span className="text-xs text-slate-500">
                            {skill.proficiency === null
                              ? "No level set"
                              : `${skill.proficiency}%`}
                            {" · "}
                            {skill.source === "cv" ? "from CV" : "added by you"}
                          </span>
                        </div>
                        <ProgressBar
                          value={level}
                          label={`${skill.name} proficiency`}
                          tone={level >= 85 ? "violet" : level >= 70 ? "sky" : "amber"}
                        />
                      </li>
                    );
                  })}
                </ul>
              )}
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
                    {profile && profile.portfolio_url
                      ? "Your portfolio link is live on your profile — recruiters can open it straight from there."
                      : "Profiles with a portfolio link receive up to 2× more recruiter views. Yours is still missing."}
                  </p>
                </div>
              </div>
            </Panel>
          </div>
        </div>
      </>
    );
  }

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div className="flex items-center gap-4">
          <Avatar name={fullName} initials={initialsOf(fullName)} size="lg" />
          <div>
            <h1 className="text-2xl font-bold">Good morning, {firstName}</h1>
            <p className="mt-0.5 text-sm text-slate-400">{subLine}</p>
            <p className="mt-0.5 text-xs text-slate-500">{today}</p>
          </div>
        </div>
        <Link to="/candidate/jobs" className="btn-primary">
          Browse recommended jobs
          <ArrowRight className="h-4 w-4" aria-hidden="true" />
        </Link>
      </header>

      {body}
    </div>
  );
}
