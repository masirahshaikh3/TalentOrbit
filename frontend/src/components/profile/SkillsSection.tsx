import { useState } from "react";
import { Plus, Trash2, Sparkles } from "lucide-react";
import { Panel, PanelHeader } from "../ui/Panel";
import { Badge } from "../ui/Badge";
import EmptyState from "../ui/EmptyState";
import Spinner from "../ui/Spinner";
import { InlineError, SuccessNote } from "../ui/AsyncStates";
import { TextField } from "../auth/fields";
import ProgressBar from "../ui/ProgressBar";
import {
  ApiError,
  addSkill,
  errorMessage,
  removeSkill,
  updateSkill,
  type SkillEntry,
} from "../../lib/api";

function toneFor(level: number): "violet" | "sky" | "amber" {
  if (level >= 85) return "violet";
  if (level >= 70) return "sky";
  return "amber";
}

/** Skills grid with live proficiency editing and add/remove against the API. */
export function SkillsSection({
  skills,
  onChanged,
}: {
  skills: SkillEntry[];
  onChanged: () => void;
}) {
  // Levels the candidate has moved but not yet committed live here so dragging
  // feels instant; the API call happens when the pointer or key is released.
  const [levels, setLevels] = useState<Record<number, number>>({});
  const [savingID, setSavingID] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const [name, setName] = useState("");
  const [proficiency, setProficiency] = useState("");
  const [adding, setAdding] = useState(false);
  const [nameError, setNameError] = useState<string | undefined>(undefined);

  async function commit(skill: SkillEntry) {
    const value = levels[skill.id];
    if (value == null || value === skill.proficiency) return;
    setSavingID(skill.id);
    setError(null);
    setNotice(null);
    try {
      await updateSkill(skill.id, value);
      setNotice(`${skill.name} level updated to ${value}%.`);
      onChanged();
    } catch (failure) {
      if (failure instanceof ApiError) {
        setNameError(undefined);
        setError(failure.field("proficiency") ?? errorMessage(failure));
      } else {
        setError(errorMessage(failure));
      }
    } finally {
      setSavingID(null);
    }
  }

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) {
      setNameError("Skill name is required.");
      return;
    }
    setAdding(true);
    setNameError(undefined);
    setError(null);
    setNotice(null);

    const parsed = proficiency.trim() === "" ? undefined : Number(proficiency);
    if (parsed !== undefined && (!Number.isFinite(parsed) || parsed < 0 || parsed > 100)) {
      setNameError("Proficiency must be between 0 and 100.");
      setAdding(false);
      return;
    }

    try {
      await addSkill(trimmed, parsed);
      setNotice(`${trimmed} added to your skills.`);
      setName("");
      setProficiency("");
      onChanged();
    } catch (failure) {
      if (failure instanceof ApiError) {
        setNameError(failure.field("name") ?? failure.field("proficiency") ?? undefined);
        if (!failure.field("name") && !failure.field("proficiency")) {
          setError(errorMessage(failure));
        }
      } else {
        setError(errorMessage(failure));
      }
    } finally {
      setAdding(false);
    }
  }

  async function remove(skill: SkillEntry) {
    if (!window.confirm(`Remove ${skill.name} from your skills?`)) return;
    setSavingID(skill.id);
    setError(null);
    setNotice(null);
    try {
      await removeSkill(skill.id);
      setNotice(`${skill.name} removed.`);
      onChanged();
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setSavingID(null);
    }
  }

  return (
    <Panel>
      <PanelHeader
        title="Skills"
        description="Levels you set yourself, plus anything extracted from your CV."
        action={skills.length > 0 ? <Badge tone="slate">{skills.length} skills</Badge> : null}
      />

      {notice ? <SuccessNote>{notice}</SuccessNote> : null}
      {error ? <InlineError>{error}</InlineError> : null}

      <form onSubmit={submit} className="mb-5 flex flex-wrap items-end gap-3" noValidate>
        <div className="min-w-10 flex-1">
          <TextField
            label="Add a skill"
            name="skill"
            value={name}
            maxLength={80}
            placeholder="Kubernetes"
            onChange={(event) => {
              setName(event.target.value);
              setNameError(undefined);
            }}
            error={nameError}
          />
        </div>
        <div className="w-32">
          <TextField
            label="Level %"
            name="proficiency"
            type="number"
            min={0}
            max={100}
            step={5}
            inputMode="numeric"
            value={proficiency}
            placeholder="80"
            onChange={(event) => setProficiency(event.target.value)}
          />
        </div>
        <button
          type="submit"
          disabled={adding}
          className="btn-primary disabled:cursor-not-allowed disabled:opacity-60"
        >
          {adding ? <Spinner label="Adding…" /> : <Plus className="h-4 w-4" aria-hidden="true" />}
          Add skill
        </button>
      </form>

      {skills.length === 0 ? (
        <EmptyState
          icon={<Sparkles className="h-5 w-5" aria-hidden="true" />}
          title="No skills yet"
          description="Add the technologies you work with, or upload a CV and let TalentOrbit extract them for you."
        />
      ) : (
        <ul className="grid gap-4 sm:grid-cols-2">
          {skills.map((skill) => {
            const value = levels[skill.id] ?? skill.proficiency ?? 0;
            const isSaving = savingID === skill.id;
            return (
              <li key={skill.id}>
                <div className="mb-1.5 flex items-center justify-between gap-2 text-sm">
                  <span className="flex items-center gap-2 text-slate-300">
                    {skill.name}
                    <Badge tone={skill.source === "cv" ? "cyan" : "slate"}>
                      {skill.source === "cv" ? "From CV" : "Added by you"}
                    </Badge>
                  </span>
                  <span className="text-xs text-slate-500">
                    {skill.proficiency == null && levels[skill.id] == null
                      ? "No level set"
                      : isSaving
                        ? "Saving…"
                        : `${value}%`}
                  </span>
                </div>
                <input
                  type="range"
                  min={0}
                  max={100}
                  step={5}
                  value={value}
                  aria-label={`${skill.name} proficiency`}
                  className="w-full accent-orbit-500"
                  onChange={(event) =>
                    setLevels((prev) => ({ ...prev, [skill.id]: Number(event.target.value) }))
                  }
                  onPointerUp={() => commit(skill)}
                  onKeyUp={() => commit(skill)}
                />
                <div className="mt-1.5 flex items-center justify-between gap-2">
                  <ProgressBar
                    value={value}
                    label={`${skill.name} proficiency`}
                    tone={toneFor(value)}
                    className="flex-1"
                  />
                  <button
                    type="button"
                    onClick={() => remove(skill)}
                    disabled={isSaving}
                    aria-label={`Remove ${skill.name}`}
                    className="rounded-md p-1.5 text-slate-500 transition hover:text-rose-300 disabled:opacity-60"
                  >
                    <Trash2 className="h-3.5 w-3.5" aria-hidden="true" />
                  </button>
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </Panel>
  );
}
