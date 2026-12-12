import { Check, Circle, MapPin, Mail } from "lucide-react";
import { Panel, PanelHeader } from "../../components/ui/Panel";
import { Badge } from "../../components/ui/Badge";
import ProgressBar from "../../components/ui/ProgressBar";
import DemoBanner from "../../components/ui/DemoBanner";
import Avatar from "../../components/ui/Avatar";
import {
  candidateProfile,
  experience,
  profileChecklist,
  skillOverview,
} from "../../data/demo";

export default function ProfilePage() {
  const completed = profileChecklist.filter((item) => item.done).length;

  return (
    <div className="space-y-6">
      <header>
        <h1 className="text-2xl font-bold">Profile</h1>
        <p className="mt-1 text-sm text-slate-400">
          How recruiters see you across TalentOrbit.
        </p>
      </header>

      <DemoBanner note="Profile content is sample data; editing lands with the profile API in Phase 3." />

      <div className="grid gap-5 lg:grid-cols-3">
        <div className="space-y-5 lg:col-span-2">
          <Panel>
            <div className="flex flex-wrap items-center gap-5">
              <Avatar name={candidateProfile.name} initials={candidateProfile.initials} size="lg" />
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2.5">
                  <h2 className="text-lg font-semibold">{candidateProfile.name}</h2>
                  <Badge tone="emerald">Open to work</Badge>
                </div>
                <p className="text-sm text-slate-400">{candidateProfile.headline}</p>
                <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500">
                  <span className="inline-flex items-center gap-1.5">
                    <MapPin className="h-3.5 w-3.5" aria-hidden="true" />
                    {candidateProfile.location}
                  </span>
                  <span className="inline-flex items-center gap-1.5">
                    <Mail className="h-3.5 w-3.5" aria-hidden="true" />
                    {candidateProfile.email}
                  </span>
                  <span>Member since {candidateProfile.memberSince}</span>
                </div>
              </div>
            </div>
          </Panel>

          <Panel>
            <PanelHeader
              title="Experience"
              description="Work history shown to recruiters."
            />
            <ol className="relative space-y-6 border-l border-white/10 pl-6">
              {experience.map((entry) => (
                <li key={entry.id} className="relative">
                  <span
                    aria-hidden="true"
                    className="absolute top-1.5 -left-[1.9rem] h-2.5 w-2.5 rounded-full bg-orbit-500 ring-4 ring-orbit-500/20"
                  />
                  <div className="flex flex-wrap items-baseline justify-between gap-2">
                    <h3 className="text-sm font-semibold text-slate-100">{entry.role}</h3>
                    <span className="text-xs text-slate-500">{entry.period}</span>
                  </div>
                  <p className="text-sm text-orbit-300">{entry.company}</p>
                  <ul className="mt-2 space-y-1.5">
                    {entry.highlights.map((highlight) => (
                      <li key={highlight} className="flex gap-2 text-sm text-slate-400">
                        <span aria-hidden="true" className="mt-2 h-1 w-1 shrink-0 rounded-full bg-slate-600" />
                        {highlight}
                      </li>
                    ))}
                  </ul>
                </li>
              ))}
            </ol>
          </Panel>

          <Panel>
            <PanelHeader title="Skills" description="Proficiency and market demand." />
            <ul className="grid gap-4 sm:grid-cols-2">
              {skillOverview.map((skill) => (
                <li key={skill.name}>
                  <div className="mb-1.5 flex items-center justify-between text-sm">
                    <span className="text-slate-300">{skill.name}</span>
                    <span className="text-xs text-slate-500">{skill.proficiency}%</span>
                  </div>
                  <ProgressBar
                    value={skill.proficiency}
                    label={`${skill.name} proficiency`}
                    tone={skill.proficiency >= 85 ? "violet" : skill.proficiency >= 70 ? "sky" : "amber"}
                  />
                </li>
              ))}
            </ul>
          </Panel>
        </div>

        <div className="space-y-5">
          <Panel>
            <PanelHeader title="Completion" description={`${completed} of ${profileChecklist.length} steps done.`} />
            <div className="flex items-baseline justify-between">
              <span className="text-3xl font-bold">{candidateProfile.profileCompletion}%</span>
              <span className="text-xs text-slate-500">updated today</span>
            </div>
            <ProgressBar
              value={candidateProfile.profileCompletion}
              label="Profile completion"
              className="mt-3"
            />
            <ul className="mt-4 space-y-3">
              {profileChecklist.map((item) => (
                <li key={item.id} className="flex items-start gap-2.5">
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
                    <span className="block text-xs text-slate-500">{item.detail}</span>
                  </span>
                </li>
              ))}
            </ul>
          </Panel>

          <Panel>
            <PanelHeader title="Preferences" description="Used for job matching in Phase 3." />
            <dl className="space-y-3 text-sm">
              {[
                ["Desired roles", "Senior Frontend, Design Engineer"],
                ["Work mode", "Hybrid or Remote"],
                ["Notice period", "4 weeks"],
                ["Salary range", "€80k – €105k"],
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
