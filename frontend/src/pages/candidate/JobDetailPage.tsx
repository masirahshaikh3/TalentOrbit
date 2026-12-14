import { useEffect, useState, type FormEvent } from "react";
import { Link, useParams } from "react-router-dom";
import { ArrowLeft, CheckCircle2, Clock, MapPin, SearchX, Wallet } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge, MatchScore } from "../../components/ui/Badge";
import EmptyState from "../../components/ui/EmptyState";
import { ErrorBlock, InlineError, LoadingBlock, SuccessNote } from "../../components/ui/AsyncStates";
import { useAsync } from "../../lib/useAsync";
import { ApiError, applyToJob, errorMessage, fetchCVs, fetchJob } from "../../lib/api";
import { formatSalary, initialsOf, relativeTime } from "../../lib/format";

export default function JobDetailPage() {
  const { jobId } = useParams<{ jobId: string }>();
  const id = Number(jobId);

  const { data, error, loading, reload } = useAsync(
    () => Promise.all([fetchJob(id), fetchCVs()]),
    [jobId],
  );

  const job = data ? data[0].job : null;
  const cvs = data ? data[1].cvs : [];

  const [cvId, setCvId] = useState("none");
  const [coverNote, setCoverNote] = useState("");
  const [pending, setPending] = useState(false);
  const [applied, setApplied] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);
  const [fieldError, setFieldError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);

  // A different listing means a different application — reset the form state.
  useEffect(() => {
    setCvId("none");
    setCoverNote("");
    setApplied(false);
    setNotice(null);
    setFieldError(null);
    setSubmitError(null);
  }, [jobId]);

  const backLink = (
    <Link
      to="/candidate/jobs"
      className="inline-flex items-center gap-1.5 text-sm font-medium text-slate-400 transition hover:text-slate-200"
    >
      <ArrowLeft className="h-4 w-4" aria-hidden="true" />
      Back to job board
    </Link>
  );

  if (loading && !data) {
    return (
      <div className="space-y-6">
        {backLink}
        <LoadingBlock label="Loading job" />
      </div>
    );
  }

  if (error && !data) {
    const notFound = error instanceof ApiError && error.code === "not_found";
    return (
      <div className="space-y-6">
        {backLink}
        {notFound ? (
          <EmptyState
            icon={<SearchX className="h-5 w-5" aria-hidden="true" />}
            title="This listing is not available"
            description="This job may have been filled or removed by the hiring team."
            action={
              <Link to="/candidate/jobs" className="btn-primary">
                <ArrowLeft className="h-4 w-4" aria-hidden="true" />
                Back to job board
              </Link>
            }
          />
        ) : (
          <ErrorBlock error={error} onRetry={reload} title="We could not load this listing" />
        )}
      </div>
    );
  }

  if (!job) {
    return (
      <div className="space-y-6">
        {backLink}
        <LoadingBlock label="Loading job" />
      </div>
    );
  }

  const hasApplied = applied || job.has_applied;
  const salary = formatSalary(job.salary_min, job.salary_max, job.salary_currency);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    setPending(true);
    setSubmitError(null);
    setFieldError(null);
    setNotice(null);
    try {
      await applyToJob(job!.id, {
        cv_id: cvId === "none" ? null : Number(cvId),
        cover_note: coverNote,
      });
      setApplied(true);
      setNotice("Application submitted");
    } catch (err) {
      if (err instanceof ApiError && (err.code === "already_applied" || err.status === 409)) {
        setApplied(true);
        setNotice(err.message);
      } else if (err instanceof ApiError && err.field("cover_note")) {
        setFieldError(err.field("cover_note") ?? null);
      } else {
        setSubmitError(errorMessage(err));
      }
    } finally {
      setPending(false);
    }
  }

  return (
    <div className="space-y-6">
      {backLink}

      <header className="panel p-6">
        <div className="flex flex-wrap items-start gap-4">
          <span className="inline-flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-orbit-600/80 to-ink-800 text-sm font-bold text-orbit-200 ring-1 ring-white/10">
            {initialsOf(job.company)}
          </span>
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2.5">
              <h1 className="text-2xl font-bold">{job.title}</h1>
              {job.match_score !== null ? <MatchScore score={job.match_score} /> : null}
            </div>
            <p className="mt-1 text-sm text-slate-400">
              {job.company} · {job.employment_type} · {job.work_mode}
            </p>
            <div className="mt-3 flex flex-wrap items-center gap-x-5 gap-y-2 text-sm text-slate-500">
              <span className="inline-flex items-center gap-1.5">
                <MapPin className="h-4 w-4" aria-hidden="true" />
                {job.location}
              </span>
              <span className="inline-flex items-center gap-1.5">
                <Wallet className="h-4 w-4" aria-hidden="true" />
                {salary || "Salary not listed"}
              </span>
              <span className="inline-flex items-center gap-1.5">
                <Clock className="h-4 w-4" aria-hidden="true" />
                Posted {relativeTime(job.published_at ?? job.created_at)}
              </span>
            </div>
          </div>
        </div>
      </header>

      <div className="grid gap-5 lg:grid-cols-3">
        <div className="space-y-5 lg:col-span-2">
          <Panel>
            <PanelHeader title="About the role" />
            <p className="text-sm leading-relaxed text-slate-300">{job.description}</p>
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
                <Badge key={skill.name} tone="violet">
                  {skill.name}
                </Badge>
              ))}
            </div>
          </Panel>

          {hasApplied ? (
            <Panel className="border-sky-400/25 bg-sky-400/6">
              {notice ? <SuccessNote>{notice}</SuccessNote> : null}
              <h2 className="mt-3 text-sm font-semibold text-sky-100">
                You have applied to this role
              </h2>
              <p className="mt-2 text-sm leading-relaxed text-sky-200/80">
                Your application is with the hiring team. Follow every stage from your
                applications page.
              </p>
              <Link to="/candidate/applications" className="btn-ghost mt-4 w-full">
                Track existing applications
              </Link>
            </Panel>
          ) : (
            <Panel className="border-sky-400/25 bg-sky-400/6">
              <h2 className="text-sm font-semibold text-sky-100">Apply for this role</h2>
              <form onSubmit={handleSubmit} className="mt-3 space-y-4">
                <div>
                  <label className="label" htmlFor="apply-cv">
                    CV
                  </label>
                  <select
                    id="apply-cv"
                    className="field"
                    value={cvId}
                    onChange={(event) => setCvId(event.target.value)}
                    disabled={pending}
                  >
                    <option value="none">No CV attached</option>
                    {cvs.map((cv) => (
                      <option key={cv.id} value={String(cv.id)}>
                        {cv.original_name}
                      </option>
                    ))}
                  </select>
                  {cvs.length === 0 ? (
                    <p className="mt-1.5 text-xs leading-relaxed text-sky-200/80">
                      You have not uploaded a CV yet.{" "}
                      <Link
                        to="/candidate/profile"
                        className="font-semibold text-sky-100 underline"
                      >
                        Upload one
                      </Link>{" "}
                      to attach it to this application.
                    </p>
                  ) : null}
                </div>

                <div>
                  <label className="label" htmlFor="apply-cover-note">
                    Cover note
                  </label>
                  <textarea
                    id="apply-cover-note"
                    rows={4}
                    required
                    value={coverNote}
                    onChange={(event) => setCoverNote(event.target.value)}
                    disabled={pending}
                    placeholder="Tell the team why you are a good fit…"
                    className={`field${fieldError ? " field-error" : ""}`}
                  />
                  {fieldError ? (
                    <p className="mt-1.5 text-xs text-rose-300">{fieldError}</p>
                  ) : null}
                </div>

                {submitError ? <InlineError>{submitError}</InlineError> : null}

                <button type="submit" className="btn-primary w-full" disabled={pending}>
                  {pending ? "Submitting…" : "Submit application"}
                </button>
              </form>
            </Panel>
          )}
        </div>
      </div>
    </div>
  );
}
