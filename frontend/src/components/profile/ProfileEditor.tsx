import { useState } from "react";
import { TextField, FormNotice } from "../auth/fields";
import Spinner from "../ui/Spinner";
import {
  ApiError,
  errorMessage,
  saveProfile,
  type CandidateProfile,
  type ProfileInput,
} from "../../lib/api";

const WORK_MODES = ["Remote", "Hybrid", "On-site"];

/** Field names the backend reports validation errors against. */
const PROFILE_FIELDS = [
  "headline",
  "summary",
  "location",
  "portfolio_url",
  "desired_roles",
  "work_mode",
  "notice_period",
  "salary_currency",
  "salary_min",
  "salary_max",
] as const;

function toCSV(roles: string[]): string {
  return roles.join(", ");
}

function parseNumber(value: string): number | null {
  const trimmed = value.trim();
  if (trimmed === "") return null;
  const parsed = Number(trimmed);
  return Number.isFinite(parsed) ? Math.round(parsed) : null;
}

/**
 * The editable form for the profile row. Every field is sent on save because
 * the endpoint replaces the whole row.
 */
export function ProfileEditor({
  profile,
  onSaved,
  onCancel,
}: {
  profile: CandidateProfile;
  onSaved: () => void;
  onCancel: () => void;
}) {
  const [headline, setHeadline] = useState(profile.headline);
  const [summary, setSummary] = useState(profile.summary);
  const [location, setLocation] = useState(profile.location);
  const [portfolioURL, setPortfolioURL] = useState(profile.portfolio_url);
  const [openToWork, setOpenToWork] = useState(profile.open_to_work);
  const [desiredRoles, setDesiredRoles] = useState(toCSV(profile.desired_roles));
  const [workMode, setWorkMode] = useState(profile.work_mode);
  const [noticePeriod, setNoticePeriod] = useState(profile.notice_period);
  const [salaryMin, setSalaryMin] = useState(
    profile.salary_min == null ? "" : String(profile.salary_min),
  );
  const [salaryMax, setSalaryMax] = useState(
    profile.salary_max == null ? "" : String(profile.salary_max),
  );
  const [salaryCurrency, setSalaryCurrency] = useState(profile.salary_currency);

  const [pending, setPending] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    setPending(true);
    setErrors({});
    setFormError(null);

    const min = parseNumber(salaryMin);
    const max = parseNumber(salaryMax);
    if (min != null && max != null && min > max) {
      setErrors({ salary_max: "Maximum salary must not be lower than the minimum." });
      setPending(false);
      return;
    }

    const input: ProfileInput = {
      headline: headline.trim(),
      summary: summary.trim(),
      location: location.trim(),
      portfolio_url: portfolioURL.trim(),
      open_to_work: openToWork,
      desired_roles: desiredRoles
        .split(",")
        .map((role) => role.trim())
        .filter(Boolean),
      work_mode: workMode,
      notice_period: noticePeriod.trim(),
      salary_min: min,
      salary_max: max,
      salary_currency: salaryCurrency.trim().toUpperCase(),
    };

    try {
      await saveProfile(input);
      onSaved();
    } catch (error) {
      if (error instanceof ApiError) {
        const fieldErrors: Record<string, string> = {};
        for (const field of PROFILE_FIELDS) {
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
          label="Headline"
          name="headline"
          value={headline}
          maxLength={140}
          placeholder="Senior Backend Engineer"
          onChange={(event) => setHeadline(event.target.value)}
          error={errors.headline}
        />
        <TextField
          label="Location"
          name="location"
          value={location}
          maxLength={160}
          placeholder="Lisbon, Portugal"
          onChange={(event) => setLocation(event.target.value)}
          error={errors.location}
        />
      </div>

      <div>
        <label htmlFor="profile-summary" className="label">
          Professional summary
        </label>
        <textarea
          id="profile-summary"
          name="summary"
          rows={4}
          maxLength={5000}
          className="field resize-y"
          value={summary}
          placeholder="A short paragraph about the work you do and the problems you like solving."
          onChange={(event) => setSummary(event.target.value)}
          aria-invalid={errors.summary ? true : undefined}
        />
        {errors.summary ? (
          <p role="alert" className="mt-1.5 text-xs font-medium text-rose-300">
            {errors.summary}
          </p>
        ) : null}
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <TextField
          label="Portfolio or website"
          name="portfolio_url"
          type="url"
          inputMode="url"
          value={portfolioURL}
          placeholder="https://yoursite.dev"
          onChange={(event) => setPortfolioURL(event.target.value)}
          error={errors.portfolio_url}
        />
        <TextField
          label="Desired roles"
          name="desired_roles"
          value={desiredRoles}
          placeholder="Backend Engineer, Platform Engineer"
          hint="Separate each role with a comma."
          onChange={(event) => setDesiredRoles(event.target.value)}
          error={errors.desired_roles}
        />
        <div>
          <label htmlFor="profile-work-mode" className="label">
            Work mode
          </label>
          <select
            id="profile-work-mode"
            name="work_mode"
            className="field"
            value={workMode}
            onChange={(event) => setWorkMode(event.target.value)}
          >
            <option value="">Not set</option>
            {WORK_MODES.map((mode) => (
              <option key={mode} value={mode}>
                {mode}
              </option>
            ))}
          </select>
          {errors.work_mode ? (
            <p role="alert" className="mt-1.5 text-xs font-medium text-rose-300">
              {errors.work_mode}
            </p>
          ) : null}
        </div>
        <TextField
          label="Notice period"
          name="notice_period"
          value={noticePeriod}
          maxLength={40}
          placeholder="4 weeks"
          onChange={(event) => setNoticePeriod(event.target.value)}
          error={errors.notice_period}
        />
        <TextField
          label="Minimum salary"
          name="salary_min"
          type="number"
          min={0}
          inputMode="numeric"
          value={salaryMin}
          placeholder="70000"
          onChange={(event) => setSalaryMin(event.target.value)}
          error={errors.salary_min}
        />
        <TextField
          label="Maximum salary"
          name="salary_max"
          type="number"
          min={0}
          inputMode="numeric"
          value={salaryMax}
          placeholder="95000"
          onChange={(event) => setSalaryMax(event.target.value)}
          error={errors.salary_max}
        />
        <TextField
          label="Currency"
          name="salary_currency"
          value={salaryCurrency}
          maxLength={3}
          placeholder="EUR"
          hint="Three-letter code, e.g. EUR."
          onChange={(event) => setSalaryCurrency(event.target.value.toUpperCase())}
          error={errors.salary_currency}
        />
      </div>

      <label className="flex cursor-pointer items-start gap-2.5 text-sm text-slate-400">
        <input
          type="checkbox"
          checked={openToWork}
          onChange={(event) => setOpenToWork(event.target.checked)}
          className="mt-0.5 h-4 w-4 shrink-0 rounded border-white/20 bg-ink-950 accent-orbit-500"
        />
        <span>Open to work — show this badge to recruiters.</span>
      </label>

      {formError ? (
        <FormNotice tone="error" title="We could not save your profile">
          <p>{formError}</p>
        </FormNotice>
      ) : null}

      <div className="flex flex-wrap gap-3">
        <button
          type="submit"
          disabled={pending}
          className="btn-primary disabled:cursor-not-allowed disabled:opacity-60"
        >
          {pending ? <Spinner label="Saving…" /> : "Save profile"}
        </button>
        <button type="button" onClick={onCancel} className="btn-ghost">
          Cancel
        </button>
      </div>
    </form>
  );
}
