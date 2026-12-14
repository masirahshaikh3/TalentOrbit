import { useState } from "react";
import { Briefcase, Plus, Pencil, Trash2 } from "lucide-react";
import { Panel, PanelHeader } from "../ui/Panel";
import { Badge } from "../ui/Badge";
import EmptyState from "../ui/EmptyState";
import Spinner from "../ui/Spinner";
import { InlineError, SuccessNote } from "../ui/AsyncStates";
import { TextField } from "../auth/fields";
import {
  ApiError,
  createExperience,
  deleteExperience,
  errorMessage,
  updateExperience,
  type ExperienceEntry,
  type ExperienceInput,
} from "../../lib/api";
import { formatPeriod } from "../../lib/format";

const FIELDS = ["role", "company", "location", "start_date", "end_date", "highlights"] as const;

interface Draft {
  role: string;
  company: string;
  location: string;
  start_date: string;
  end_date: string;
  is_current: boolean;
  highlights: string;
}

const emptyDraft: Draft = {
  role: "",
  company: "",
  location: "",
  start_date: "",
  end_date: "",
  is_current: false,
  highlights: "",
};

function toDraft(entry: ExperienceEntry): Draft {
  return {
    role: entry.role,
    company: entry.company,
    location: entry.location,
    start_date: entry.start_date,
    end_date: entry.end_date,
    is_current: entry.is_current,
    highlights: entry.highlights.join("\n"),
  };
}

function toInput(draft: Draft): ExperienceInput {
  return {
    role: draft.role.trim(),
    company: draft.company.trim(),
    location: draft.location.trim(),
    start_date: draft.start_date,
    end_date: draft.is_current ? "" : draft.end_date,
    is_current: draft.is_current,
    highlights: draft.highlights
      .split("\n")
      .map((line) => line.trim())
      .filter(Boolean),
  };
}

/** The work-history timeline, with create/edit/delete against the API. */
export function ExperienceSection({
  entries,
  onChanged,
}: {
  entries: ExperienceEntry[];
  onChanged: () => void;
}) {
  const [mode, setMode] = useState<"idle" | "create" | "edit">("idle");
  const [editingID, setEditingID] = useState<number | null>(null);
  const [draft, setDraft] = useState<Draft>(emptyDraft);
  const [pending, setPending] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [deletingID, setDeletingID] = useState<number | null>(null);

  function startCreate() {
    setDraft(emptyDraft);
    setEditingID(null);
    setErrors({});
    setFormError(null);
    setNotice(null);
    setMode("create");
  }

  function startEdit(entry: ExperienceEntry) {
    setDraft(toDraft(entry));
    setEditingID(entry.id);
    setErrors({});
    setFormError(null);
    setNotice(null);
    setMode("edit");
  }

  function cancel() {
    setMode("idle");
    setErrors({});
    setFormError(null);
  }

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    setPending(true);
    setErrors({});
    setFormError(null);

    const input = toInput(draft);
    if (!input.start_date) {
      setErrors({ start_date: "Start date is required." });
      setPending(false);
      return;
    }
    if (!input.is_current && input.end_date && input.end_date < input.start_date) {
      setErrors({ end_date: "End date must not be before the start date." });
      setPending(false);
      return;
    }

    try {
      if (mode === "edit" && editingID != null) {
        await updateExperience(editingID, input);
        setNotice("Experience entry updated.");
      } else {
        await createExperience(input);
        setNotice("Experience entry added.");
      }
      setMode("idle");
      setEditingID(null);
      onChanged();
    } catch (error) {
      if (error instanceof ApiError) {
        const fieldErrors: Record<string, string> = {};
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

  async function remove(entry: ExperienceEntry) {
    if (!window.confirm(`Delete the ${entry.role} role at ${entry.company}?`)) return;
    setDeletingID(entry.id);
    setNotice(null);
    setFormError(null);
    try {
      await deleteExperience(entry.id);
      setNotice("Experience entry deleted.");
      onChanged();
    } catch (error) {
      setFormError(errorMessage(error));
    } finally {
      setDeletingID(null);
    }
  }

  const set = (key: keyof Draft) => (event: { target: { value: string } }) =>
    setDraft((prev) => ({ ...prev, [key]: event.target.value }));

  return (
    <Panel>
      <PanelHeader
        title="Experience"
        description="Work history shown to recruiters."
        action={
          mode === "idle" ? (
            <button type="button" onClick={startCreate} className="btn-ghost">
              <Plus className="h-4 w-4" aria-hidden="true" />
              Add experience
            </button>
          ) : null
        }
      />

      {notice ? <SuccessNote>{notice}</SuccessNote> : null}
      {formError ? <InlineError>{formError}</InlineError> : null}

      {mode !== "idle" ? (
        <form onSubmit={submit} className="mb-6 space-y-4 rounded-lg border border-white/8 bg-white/2 p-4" noValidate>
          <h3 className="text-sm font-semibold text-slate-100">
            {mode === "edit" ? "Edit experience" : "Add experience"}
          </h3>
          <div className="grid gap-4 sm:grid-cols-2">
            <TextField
              label="Role"
              name="role"
              value={draft.role}
              placeholder="Backend Engineer"
              onChange={set("role")}
              error={errors.role}
            />
            <TextField
              label="Company"
              name="company"
              value={draft.company}
              placeholder="Acme Corp"
              onChange={set("company")}
              error={errors.company}
            />
            <TextField
              label="Location"
              name="location"
              value={draft.location}
              placeholder="Lisbon"
              onChange={set("location")}
              error={errors.location}
            />
            <TextField
              label="Start date"
              name="start_date"
              type="date"
              value={draft.start_date}
              onChange={set("start_date")}
              error={errors.start_date}
            />
            <TextField
              label="End date"
              name="end_date"
              type="date"
              value={draft.end_date}
              disabled={draft.is_current}
              onChange={set("end_date")}
              error={errors.end_date}
              hint={draft.is_current ? "Hidden while this is your current role." : undefined}
            />
            <div className="flex items-end pb-1">
              <label className="flex cursor-pointer items-center gap-2.5 text-sm text-slate-400">
                <input
                  type="checkbox"
                  checked={draft.is_current}
                  onChange={(event) =>
                    setDraft((prev) => ({
                      ...prev,
                      is_current: event.target.checked,
                      end_date: event.target.checked ? "" : prev.end_date,
                    }))
                  }
                  className="h-4 w-4 shrink-0 rounded border-white/20 bg-ink-950 accent-orbit-500"
                />
                I currently work here
              </label>
            </div>
          </div>

          <div>
            <label htmlFor="experience-highlights" className="label">
              Highlights
            </label>
            <textarea
              id="experience-highlights"
              name="highlights"
              rows={4}
              className="field resize-y"
              value={draft.highlights}
              placeholder={"Cut p95 latency by 40%\nOwned the billing service migration"}
              onChange={(event) => setDraft((prev) => ({ ...prev, highlights: event.target.value }))}
              aria-invalid={errors.highlights ? true : undefined}
            />
            <p className="mt-1.5 text-xs text-slate-500">One bullet point per line.</p>
            {errors.highlights ? (
              <p role="alert" className="mt-1.5 text-xs font-medium text-rose-300">
                {errors.highlights}
              </p>
            ) : null}
          </div>

          <div className="flex flex-wrap gap-3">
            <button
              type="submit"
              disabled={pending}
              className="btn-primary disabled:cursor-not-allowed disabled:opacity-60"
            >
              {pending ? <Spinner label="Saving…" /> : mode === "edit" ? "Save changes" : "Add entry"}
            </button>
            <button type="button" onClick={cancel} className="btn-ghost">
              Cancel
            </button>
          </div>
        </form>
      ) : null}

      {entries.length === 0 && mode === "idle" ? (
        <EmptyState
          icon={<Briefcase className="h-5 w-5" aria-hidden="true" />}
          title="No experience added yet"
          description="Add the roles you have held so recruiters can see your track record."
          action={
            <button type="button" onClick={startCreate} className="btn-ghost">
              Add your first role
            </button>
          }
        />
      ) : entries.length === 0 ? null : (
        <ol className="relative space-y-6 border-l border-white/10 pl-6">
          {entries.map((entry) => (
            <li key={entry.id} className="relative">
              <span
                aria-hidden="true"
                className="absolute top-1.5 -left-[1.9rem] h-2.5 w-2.5 rounded-full bg-orbit-500 ring-4 ring-orbit-500/20"
              />
              <div className="flex flex-wrap items-baseline justify-between gap-2">
                <h3 className="text-sm font-semibold text-slate-100">{entry.role}</h3>
                <span className="text-xs text-slate-500">
                  {formatPeriod(entry.start_date, entry.end_date, entry.is_current)}
                </span>
              </div>
              <p className="text-sm text-orbit-300">
                {entry.company}
                {entry.location ? ` · ${entry.location}` : ""}
              </p>
              {entry.highlights.length > 0 ? (
                <ul className="mt-2 space-y-1.5">
                  {entry.highlights.map((highlight) => (
                    <li key={highlight} className="flex gap-2 text-sm text-slate-400">
                      <span aria-hidden="true" className="mt-2 h-1 w-1 shrink-0 rounded-full bg-slate-600" />
                      {highlight}
                    </li>
                  ))}
                </ul>
              ) : null}
              <div className="mt-2 flex flex-wrap gap-2">
                <button
                  type="button"
                  onClick={() => startEdit(entry)}
                  className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-400 transition hover:text-slate-200"
                >
                  <Pencil className="h-3.5 w-3.5" aria-hidden="true" />
                  Edit
                </button>
                <button
                  type="button"
                  onClick={() => remove(entry)}
                  disabled={deletingID === entry.id}
                  className="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-400 transition hover:text-rose-300 disabled:opacity-60"
                >
                  <Trash2 className="h-3.5 w-3.5" aria-hidden="true" />
                  {deletingID === entry.id ? "Deleting…" : "Delete"}
                </button>
                {entry.is_current ? <Badge tone="emerald">Current</Badge> : null}
              </div>
            </li>
          ))}
        </ol>
      )}
    </Panel>
  );
}
