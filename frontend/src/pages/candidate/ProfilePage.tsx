import { useState } from "react";
import { Check, Circle, Mail, MapPin, Pencil } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge } from "../../components/ui/Badge";
import ProgressBar from "../../components/ui/ProgressBar";
import Avatar from "../../components/ui/Avatar";
import { ErrorBlock, LoadingBlock, SuccessNote } from "../../components/ui/AsyncStates";
import { ProfileEditor } from "../../components/profile/ProfileEditor";
import { ExperienceSection } from "../../components/profile/ExperienceSection";
import { EducationSection } from "../../components/profile/EducationSection";
import { SkillsSection } from "../../components/profile/SkillsSection";
import { CVSection } from "../../components/profile/CVSection";
import { useAuth } from "../../lib/auth";
import { useAsync } from "../../lib/useAsync";
import { fetchCVs, fetchProfile, type CV, type ProfilePayload } from "../../lib/api";
import { formatMonthYear, formatSalary, initialsOf } from "../../lib/format";

export default function ProfilePage() {
  const { user } = useAuth();
  const { data, error, reload } = useAsync(
    () => Promise.all([fetchProfile(), fetchCVs()]),
    [],
  );

  const [editing, setEditing] = useState(false);
  const [savedNote, setSavedNote] = useState<string | null>(null);

  const header = (
    <header>
      <h1 className="text-2xl font-bold">Profile</h1>
      <p className="mt-1 text-sm text-slate-400">
        How recruiters see you across TalentOrbit.
      </p>
    </header>
  );

  if (!data) {
    return (
      <div className="space-y-6">
        {header}
        {error ? (
          <ErrorBlock error={error} onRetry={reload} title="We could not load your profile" />
        ) : (
          <LoadingBlock label="Loading profile" />
        )}
      </div>
    );
  }

  const [payload, cvPayload] = data as [ProfilePayload, { cvs: CV[] }];
  const { profile, experience, education, skills, completion } = payload;
  const cvs = cvPayload.cvs;
  const name = user?.full_name ?? "Your profile";
  const email = user?.email ?? "";
  const doneCount = completion.items.filter((item) => item.done).length;

  return (
    <div className="space-y-6">
      {header}

      {savedNote ? <SuccessNote>{savedNote}</SuccessNote> : null}

      <div className="grid gap-5 lg:grid-cols-3">
        <div className="space-y-5 lg:col-span-2">
          <Panel>
            <div className="flex flex-wrap items-start gap-5">
              <Avatar name={name} initials={initialsOf(name)} size="lg" />
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2.5">
                  <h2 className="text-lg font-semibold">{name}</h2>
                  {profile.open_to_work ? <Badge tone="emerald">Open to work</Badge> : null}
                </div>
                <p className="text-sm text-slate-400">
                  {profile.headline || "Add a headline so recruiters know what you do."}
                </p>
                <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500">
                  {profile.location ? (
                    <span className="inline-flex items-center gap-1.5">
                      <MapPin className="h-3.5 w-3.5" aria-hidden="true" />
                      {profile.location}
                    </span>
                  ) : null}
                  {email ? (
                    <span className="inline-flex items-center gap-1.5">
                      <Mail className="h-3.5 w-3.5" aria-hidden="true" />
                      {email}
                    </span>
                  ) : null}
                  {user?.created_at ? (
                    <span>Member since {formatMonthYear(user.created_at)}</span>
                  ) : null}
                </div>
              </div>
              {!editing ? (
                <button type="button" onClick={() => setEditing(true)} className="btn-ghost">
                  <Pencil className="h-4 w-4" aria-hidden="true" />
                  Edit profile
                </button>
              ) : null}
            </div>

            {editing ? (
              <div className="mt-5 border-t border-white/8 pt-5">
                <ProfileEditor
                  profile={profile}
                  onCancel={() => setEditing(false)}
                  onSaved={() => {
                    setEditing(false);
                    setSavedNote("Profile saved.");
                    reload();
                  }}
                />
              </div>
            ) : null}
          </Panel>

          <ExperienceSection entries={experience} onChanged={reload} />
          <EducationSection entries={education} onChanged={reload} />
          <SkillsSection skills={skills} onChanged={reload} />
          <CVSection cvs={cvs} onChanged={reload} />
        </div>

        <div className="space-y-5">
          <Panel>
            <PanelHeader
              title="Completion"
              description={`${doneCount} of ${completion.items.length} steps done.`}
            />
            <div className="flex items-baseline justify-between">
              <span className="text-3xl font-bold">{completion.percent}%</span>
              <span className="text-xs text-slate-500">updated from your profile</span>
            </div>
            <ProgressBar
              value={completion.percent}
              label="Profile completion"
              className="mt-3"
            />
            <ul className="mt-4 space-y-3">
              {completion.items.map((item) => (
                <li key={item.key} className="flex items-start gap-2.5">
                  <span
                    aria-hidden="true"
                    className={`mt-0.5 inline-flex h-4.5 w-4.5 shrink-0 items-center justify-center rounded-full ${
                      item.done ? "bg-emerald-400/15 text-emerald-300" : "bg-white/6 text-slate-500"
                    }`}
                  >
                    {item.done ? (
                      <Check className="h-3 w-3" />
                    ) : (
                      <Circle className="h-2.5 w-2.5" />
                    )}
                  </span>
                  <span className={item.done ? "text-sm text-slate-400" : "text-sm text-slate-200"}>
                    {item.label}
                  </span>
                </li>
              ))}
            </ul>
          </Panel>

          <Panel>
            <PanelHeader title="Preferences" description="Used for job matching." />
            <dl className="space-y-3 text-sm">
              {[
                [
                  "Desired roles",
                  profile.desired_roles.length > 0 ? profile.desired_roles.join(", ") : "Not set",
                ],
                ["Work mode", profile.work_mode || "Not set"],
                ["Notice period", profile.notice_period || "Not set"],
                [
                  "Salary range",
                  formatSalary(profile.salary_min, profile.salary_max, profile.salary_currency) ||
                    "Not set",
                ],
              ].map(([term, value]) => (
                <div key={term} className="flex items-start justify-between gap-4">
                  <dt className="text-slate-500">{term}</dt>
                  <dd className="text-right text-slate-300">{value}</dd>
                </div>
              ))}
            </dl>
          </Panel>
        </div>
      </div>
    </div>
  );
}
