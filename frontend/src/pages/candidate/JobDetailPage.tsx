import { Link, useParams } from "react-router-dom";
import { ArrowLeft, CheckCircle2, Clock, MapPin, Wallet } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge, MatchScore } from "../../components/ui/Badge";
import DemoBanner from "../../components/ui/DemoBanner";
import { recommendedJobs } from "../../data/demo";
import { relativeTime } from "../../lib/format";

export default function JobDetailPage() {
  const { jobId } = useParams<{ jobId: string }>();
  const job = recommendedJobs.find((entry) => entry.id === jobId);

  if (!job) {
    return (
      <div className="space-y-6">
        <h1 className="text-2xl font-bold">Job not found</h1>
        <p className="text-sm text-slate-400">
          No demo job matches <code className="rounded bg-white/6 px-1.5 py-0.5">{jobId}</code>.
        </p>
        <Link to="/candidate/jobs" className="btn-primary">
          <ArrowLeft className="h-4 w-4" aria-hidden="true" />
          Back to job board
        </Link>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <Link
        to="/candidate/jobs"
        className="inline-flex items-center gap-1.5 text-sm font-medium text-slate-400 transition hover:text-slate-200"
      >
        <ArrowLeft className="h-4 w-4" aria-hidden="true" />
        Back to job board
      </Link>

      <header className="panel p-6">
        <div className="flex flex-wrap items-start gap-4">
          <span className="inline-flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-orbit-600/80 to-ink-800 text-sm font-bold text-orbit-200 ring-1 ring-white/10">
            {job.companyInitials}
          </span>
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2.5">
              <h1 className="text-2xl font-bold">{job.title}</h1>
              <MatchScore score={job.matchScore} />
            </div>
            <p className="mt-1 text-sm text-slate-400">
              {job.company} · {job.employmentType} · {job.workMode}
            </p>
            <div className="mt-3 flex flex-wrap items-center gap-x-5 gap-y-2 text-sm text-slate-500">
              <span className="inline-flex items-center gap-1.5">
                <MapPin className="h-4 w-4" aria-hidden="true" />
                {job.location}
              </span>
              <span className="inline-flex items-center gap-1.5">
                <Wallet className="h-4 w-4" aria-hidden="true" />
                {job.salary}
              </span>
              <span className="inline-flex items-center gap-1.5">
                <Clock className="h-4 w-4" aria-hidden="true" />
                Posted {relativeTime(job.postedAt)}
              </span>
            </div>
          </div>
        </div>
      </header>

      <DemoBanner note="This is a sample listing used to demonstrate the job detail view." />

      <div className="grid gap-5 lg:grid-cols-3">
        <div className="space-y-5 lg:col-span-2">
          <Panel>
            <PanelHeader title="About the role" />
            <p className="text-sm leading-relaxed text-slate-300">{job.summary}</p>
          </Panel>

          <Panel>
            <PanelHeader title="Requirements" description="What the hiring team is looking for." />
            <ul className="space-y-3">
              {job.requirements.map((requirement) => (
                <li key={requirement} className="flex gap-2.5 text-sm text-slate-300">
                  <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-emerald-400" aria-hidden="true" />
                  {requirement}
                </li>
              ))}
            </ul>
          </Panel>
        </div>

        <div className="space-y-5">
          <Panel>
            <PanelHeader title="Skills" description="Matched against your profile." />
            <div className="flex flex-wrap gap-1.5">
              {job.skills.map((skill) => (
                <Badge key={skill} tone="violet">
                  {skill}
                </Badge>
              ))}
            </div>
          </Panel>

          <Panel className="border-sky-400/25 bg-sky-400/6">
            <h2 className="text-sm font-semibold text-sky-100">Applying is a Phase 3 feature</h2>
            <p className="mt-2 text-sm leading-relaxed text-sky-200/80">
              The application submission API does not exist yet, so there is no apply button here on
              purpose. When it ships, this panel becomes a one-click apply with your saved CV.
            </p>
            <Link to="/candidate/applications" className="btn-ghost mt-4 w-full">
              Track existing applications
            </Link>
          </Panel>
        </div>
      </div>
    </div>
  );
}
