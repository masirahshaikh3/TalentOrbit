import { useState } from "react";
import { TextField, FormNotice } from "../auth/fields";
import Spinner from "../ui/Spinner";
import {
  ApiError,
  createJob,
  errorMessage,
  updateJob,
  type Job,
  type JobInput,
} from "../../lib/api";

const WORK_MODES = ["Remote", "Hybrid", "On-site"];
const EMPLOYMENT_TYPES = ["Full-time", "Part-time", "Contract", "Internship"];
const EXPERIENCE_LEVELS = ["Junior", "Mid", "Senior", "Lead"];

const FIELDS = [
  "company",
  "title",
  "description",
  "requirements",
  "location",
  "work_mode",
  "employment_type",
  "experience_level",
  "salary_min",
  "salary_max",
  "salary_currency",
  "skills",
] as const;

interface Draft {
  company: string;
  title: string;
  description: string;
  requirements: string;
  location: string;
  work_mode: string;
  employment_type: string;
  experience_level: string;
  salary_min: string;
  salary_max: string;
  salary_currency: string;
  skills: string;
}

function fromJob(job: Job): Draft {
  return {
    company: job.company,
    title: job.title,
    description: job.description,
    requirements: job.requirements.join("\n"),
    location: job.location,
    work_mode: job.work_mode,
    employment_type: job.employment_type,
    experience_level: job.experience_level,
    salary_min: job.salary_min == null ? "" : String(job.salary_min),
    salary_max: job.salary_max == null ? "" : String(job.salary_max),
    salary_currency: job.salary_currency,
    skills: job.skills.map((skill) => skill.name).join(", "),
  };
}

const emptyDraft: Draft = {
  company: "",
  title: "",
  description: "",
  requirements: "",
  location: "",
  work_mode: "Remote",
  employment_type: "Full-time",
  experience_level: "Mid",
  salary_min: "",
  salary_max: "",
  salary_currency: "EUR",
  skills: "",
};

function parseNumber(value: string): number | null {
  const trimmed = value.trim();
  if (trimmed === "") return null;
  const parsed = Number(trimmed);
  return Number.isFinite(parsed) ? Math.round(parsed) : null;
}

function toList(value: string): string[] {
  return value
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean);
}

/** Create/edit form for a job listing, matching the jobs API exactly. */
export function JobForm({
  job,
  onDone,
  onCancel,
}: {
  job?: Job;
  onDone: () => void;
  onCancel: () => void;
}) {
  const [draft, setDraft] = useState<Draft>(job ? fromJob(job) : emptyDraft);
  const [pending, setPending] = useState(false);
  const [errors, setErrors] = useState<Record<string, string | undefined>>({});
  const [formError, setFormError] = useState<string | null>(null);

  const set = (key: keyof Draft) => (event: { target: { value: string } }) => {
    setDraft((prev) => ({ ...prev, [key]: event.target.value }));
    setErrors((prev) => ({ ...prev, [key]: undefined }));
  };

  async function submit(event: React.FormEvent) {
    event.preventDefault();

    const clientErrors: Record<string, string | undefined> = {};
    if (!draft.company.trim()) clientErrors.company = "Company is required.";
    if (!draft.title.trim()) clientErrors.title = "Job title is required.";
    if (!draft.description.trim()) clientErrors.description = "Description is required.";
    if (!draft.location.trim()) clientErrors.location = "Location is required.";
    const min = parseNumber(draft.salary_min);
    const max = parseNumber(draft.salary_max);
    if (min != null && max != null && min > max) {
      clientErrors.salary_max = "Maximum salary must not be lower than the minimum.";
    }
    if (Object.keys(clientErrors).length > 0) {
      setErrors(clientErrors);
      return;
    }

    const input: JobInput = {
      company: draft.company.trim(),
      title: draft.title.trim(),
      description: draft.description.trim(),
      requirements: toList(draft.requirements),
      location: draft.location.trim(),
      work_mode: draft.work_mode,
      employment_type: draft.employment_type,
      experience_level: draft.experience_level,
      salary_min: min,
      salary_max: max,
      salary_currency: draft.salary_currency.trim().toUpperCase(),
      skills: draft.skills
        .split(",")
        .map((skill) => skill.trim())
        .filter(Boolean),
    };

    setPending(true);
    setErrors({});
    setFormError(null);
    try {
      if (job) {
        await updateJob(job.id, input);
      } else {
        await createJob(input);
      }
      onDone();
    } catch (error) {
      if (error instanceof ApiError) {
        const fieldErrors: Record<string, string | undefined> = {};
        for (const field of FIELDS) {
          const message = error.field(field);
          if (message) fieldErrors[field] = message;
        }
        if (Object.keys(fieldErrors).length > 0) {
          setErrors(fieldErrors);
        } else {
          setFormError(errorMessage(error));
        }
      } else {
        setFormError(errorMessage(error));
      }
    } finally {
      setPending(false);
    }
  }

  return (
    <form onSubmit={submit} className="space-y-4" noValidate>
      <div className="grid gap-4 sm:grid-cols-2">
        <TextField
          label="Company"
          name="company"
          value={draft.company}
          maxLength={120}
          placeholder="Acme Corp"
          onChange={set("company")}
          error={errors.company}
        />
        <TextField
          label="Job title"
          name="title"
          value={draft.title}
          maxLength={160}
          placeholder="Backend Engineer"
          onChange={set("title")}
          error={errors.title}
        />
        <TextField
          label="Location"
          name="location"
          value={draft.location}
          maxLength={160}
          placeholder="Lisbon"
          onChange={set("location")}
          error={errors.location}
        />
        <div className="grid grid-cols-3 gap-3">
          <div>
            <label htmlFor="job-work-mode" className="label">
              Work mode
            </label>
            <select
              id="job-work-mode"
              name="work_mode"
              className="field"
              value={draft.work_mode}
              onChange={set("work_mode")}
            >
              {WORK_MODES.map((mode) => (
                <option key={mode} value={mode}>
                  {mode}
                </option>
              ))}
            </select>
          </div>
          <div>
            <label htmlFor="job-employment" className="label">
              Type
            </label>
            <select
              id="job-employment"
              name="employment_type"
              className="field"
              value={draft.employment_type}
              onChange={set("employment_type")}
            >
              {EMPLOYMENT_TYPES.map((type) => (
                <option key={type} value={type}>
                  {type}
                </option>
              ))}
            </select>
          </div>
          <div>
            <label htmlFor="job-experience" className="label">
              Level
            </label>
            <select
              id="job-experience"
              name="experience_level"
              className="field"
              value={draft.experience_level}
              onChange={set("experience_level")}
            >
              {EXPERIENCE_LEVELS.map((level) => (
                <option key={level} value={level}>
                  {level}
                </option>
              ))}
            </select>
          </div>
        </div>
      </div>

      <div>
        <label htmlFor="job-description" className="label">
          Description
        </label>
        <textarea
          id="job-description"
          name="description"
          rows={5}
          className="field resize-y"
          value={draft.description}
          placeholder="What the role covers and what a normal week looks like."
          onChange={(event) => {
            setDraft((prev) => ({ ...prev, description: event.target.value }));
            setErrors((prev) => ({ ...prev, description: undefined }));
          }}
          aria-invalid={errors.description ? true : undefined}
        />
        {errors.description ? (
          <p role="alert" className="mt-1.5 text-xs font-medium text-rose-300">
            {errors.description}
          </p>
        ) : null}
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div>
          <label htmlFor="job-requirements" className="label">
            Requirements
          </label>
          <textarea
            id="job-requirements"
            name="requirements"
            rows={4}
            className="field resize-y"
            value={draft.requirements}
            placeholder={"5+ years experience\nStrong communication"}
            onChange={(event) =>
              setDraft((prev) => ({ ...prev, requirements: event.target.value }))
            }
          />
          <p className="mt-1.5 text-xs text-slate-500">One requirement per line.</p>
        </div>
        <div>
          <label htmlFor="job-skills" className="label">
            Required skills
          </label>
          <textarea
            id="job-skills"
            name="skills"
            rows={4}
            className="field resize-y"
            value={draft.skills}
            placeholder="Go, PostgreSQL, Kubernetes"
            onChange={(event) => setDraft((prev) => ({ ...prev, skills: event.target.value }))}
            aria-invalid={errors.skills ? true : undefined}
          />
          <p className="mt-1.5 text-xs text-slate-500">
            Separate skills with commas — these drive candidate matching.
          </p>
          {errors.skills ? (
            <p role="alert" className="mt-1.5 text-xs font-medium text-rose-300">
              {errors.skills}
            </p>
          ) : null}
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-4">
        <TextField
          label="Minimum salary"
          name="salary_min"
          type="number"
          min={0}
          inputMode="numeric"
          value={draft.salary_min}
          placeholder="80000"
          onChange={set("salary_min")}
          error={errors.salary_min}
        />
        <TextField
          label="Maximum salary"
          name="salary_max"
          type="number"
          min={0}
          inputMode="numeric"
          value={draft.salary_max}
          placeholder="110000"
          onChange={set("salary_max")}
          error={errors.salary_max}
        />
        <TextField
          label="Currency"
          name="salary_currency"
          value={draft.salary_currency}
          maxLength={3}
          placeholder="EUR"
          onChange={(event) =>
            setDraft((prev) => ({ ...prev, salary_currency: event.target.value.toUpperCase() }))
          }
          error={errors.salary_currency}
        />
      </div>

      {formError ? (
        <FormNotice tone="error" title="We could not save this listing">
          <p>{formError}</p>
        </FormNotice>
      ) : null}

      <div className="flex flex-wrap gap-3">
        <button
          type="submit"
          disabled={pending}
          className="btn-primary disabled:cursor-not-allowed disabled:opacity-60"
        >
          {pending ? <Spinner label="Saving…" /> : job ? "Save changes" : "Create listing"}
        </button>
        <button type="button" onClick={onCancel} className="btn-ghost">
          Cancel
        </button>
      </div>
    </form>
  );
}
