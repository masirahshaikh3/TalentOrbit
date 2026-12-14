import { useState } from "react";
import { GraduationCap, Plus, Pencil, Trash2 } from "lucide-react";
import { Panel, PanelHeader } from "../ui/Panel";
import EmptyState from "../ui/EmptyState";
import Spinner from "../ui/Spinner";
import { InlineError, SuccessNote } from "../ui/AsyncStates";
import { TextField } from "../auth/fields";
import {
  ApiError,
  createEducation,
  deleteEducation,
  errorMessage,
  updateEducation,
  type EducationEntry,
  type EducationInput,
} from "../../lib/api";
import { formatPeriod } from "../../lib/format";

const FIELDS = ["institution", "degree", "field_of_study", "start_date", "end_date"] as const;

interface Draft {
  institution: string;
  degree: string;
  field_of_study: string;
  start_date: string;
  end_date: string;
  description: string;
}

const emptyDraft: Draft = {
  institution: "",
  degree: "",
  field_of_study: "",
  start_date: "",
  end_date: "",
  description: "",
};

function toDraft(entry: EducationEntry): Draft {
  return {
    institution: entry.institution,
    degree: entry.degree,
    field_of_study: entry.field_of_study,
    start_date: entry.start_date,
    end_date: entry.end_date,
    description: entry.description,
  };
}

function toInput(draft: Draft): EducationInput {
  return {
    institution: draft.institution.trim(),
    degree: draft.degree.trim(),
    field_of_study: draft.field_of_study.trim(),
    start_date: draft.start_date,
    end_date: draft.end_date,
    description: draft.description.trim(),
  };
}

/** Education history with create/edit/delete against the API. */
export function EducationSection({
  entries,
  onChanged,
}: {
  entries: EducationEntry[];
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

  function startEdit(entry: EducationEntry) {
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
    if (!input.institution || !input.degree) {
      const next: Record<string, string> = {};
      if (!input.institution) next.institution = "Institution is required.";
      if (!input.degree) next.degree = "Degree is required.";
      setErrors(next);
      setPending(false);
      return;
    }
    if (input.start_date && input.end_date && input.end_date < input.start_date) {
      setErrors({ end_date: "End date must not be before the start date." });
      setPending(false);
      return;
    }

    try {
      if (mode === "edit" && editingID != null) {
        await updateEducation(editingID, input);
        setNotice("Education entry updated.");
      } else {
        await createEducation(input);
        setNotice("Education entry added.");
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

  async function remove(entry: EducationEntry) {
    if (!window.confirm(`Delete ${entry.degree} at ${entry.institution}?`)) return;
    setDeletingID(entry.id);
    setNotice(null);
    setFormError(null);
    try {
      await deleteEducation(entry.id);
      setNotice("Education entry deleted.");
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
        title="Education"
        description="Degrees, certificates and courses."
        action={
          mode === "idle" ? (
            <button type="button" onClick={startCreate} className="btn-ghost">
              <Plus className="h-4 w-4" aria-hidden="true" />
              Add education
            </button>
          ) : null
        }
      />

      {notice ? <SuccessNote>{notice}</SuccessNote> : null}
      {formError ? <InlineError>{formError}</InlineError> : null}

      {mode !== "idle" ? (
        <form onSubmit={submit} className="mb-6 space-y-4 rounded-lg border border-white/8 bg-white/2 p-4" noValidate>
          <h3 className="text-sm font-semibold text-slate-100">
            {mode === "edit" ? "Edit education" : "Add education"}
          </h3>
          <div className="grid gap-4 sm:grid-cols-2">
            <TextField
              label="Institution"
              name="institution"
              value={draft.institution}
              placeholder="University of Lisbon"
              onChange={set("institution")}
              error={errors.institution}
            />
            <TextField
              label="Degree"
              name="degree"
              value={draft.degree}
              placeholder="MSc"
              onChange={set("degree")}
              error={errors.degree}
            />
            <TextField
              label="Field of study"
              name="field_of_study"
              value={draft.field_of_study}
              placeholder="Computer Science"
              onChange={set("field_of_study")}
              error={errors.field_of_study}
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
              onChange={set("end_date")}
              error={errors.end_date}
            />
          </div>

          <div>
            <label htmlFor="education-description" className="label">
              Description
            </label>
            <textarea
              id="education-description"
              name="description"
              rows={3}
              className="field resize-y"
              value={draft.description}
              placeholder="Thesis, focus areas or notable projects."
              onChange={(event) => setDraft((prev) => ({ ...prev, description: event.target.value }))}
            />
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
          icon={<GraduationCap className="h-5 w-5" aria-hidden="true" />}
          title="No education added yet"
          description="Add a degree, certificate or course so recruiters can see your background."
          action={
            <button type="button" onClick={startCreate} className="btn-ghost">
              Add your first entry
            </button>
          }
        />
      ) : entries.length === 0 ? null : (
        <ul className="space-y-4">
          {entries.map((entry) => (
            <li key={entry.id} className="rounded-lg border border-white/8 bg-white/2 p-4">
              <div className="flex flex-wrap items-baseline justify-between gap-2">
                <h3 className="text-sm font-semibold text-slate-100">{entry.degree}</h3>
                <span className="text-xs text-slate-500">
                  {formatPeriod(entry.start_date, entry.end_date)}
                </span>
              </div>
              <p className="text-sm text-orbit-300">
                {entry.institution}
                {entry.field_of_study ? ` · ${entry.field_of_study}` : ""}
              </p>
              {entry.description ? (
                <p className="mt-2 text-sm text-slate-400">{entry.description}</p>
              ) : null}
              <div className="mt-3 flex gap-4">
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
              </div>
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}
