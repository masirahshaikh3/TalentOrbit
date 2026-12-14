import { Link } from "react-router-dom";
import {
  ArrowRight,
  Bot,
  Briefcase,
  Building2,
  CheckCircle2,
  Database,
  FileText,
  Layers,
  Radar,
  ShieldCheck,
  Sparkles,
  UserRound,
} from "lucide-react";
import Logo from "../components/ui/Logo";
import { Badge } from "../components/ui/Badge";
import { API_BASE_URL } from "../lib/api";

const features = [
  {
    icon: Layers,
    title: "Two purpose-built workspaces",
    body: "Candidates track applications and matches; recruiters run jobs, applicants and pipelines — each with its own layout and navigation.",
  },
  {
    icon: Radar,
    title: "Live API connectivity",
    body: "Dashboards probe the Go API's health endpoint for real, so you always know whether the backend is up.",
  },
  {
    icon: ShieldCheck,
    title: "Structured, safe APIs",
    body: "JSON error envelopes, request IDs, input limits, CORS allow-lists and graceful shutdown are built into the Go server.",
  },
  {
    icon: Database,
    title: "PostgreSQL from day one",
    body: "A pooled pgx connection, versioned migrations with checksums, and a users table with role checks and Argon2id password hashes.",
  },
  {
    icon: Bot,
    title: "AI service, ready to grow",
    body: "A clean FastAPI service holds the future CV parsing, skill extraction and job matching — no paid APIs required to start.",
  },
  {
    icon: Sparkles,
    title: "Polished dark interface",
    body: "A dark navy and violet design system with responsive layouts, accessible focus states and consistent components.",
  },
];

const phases = [
  {
    label: "Phases 1–3 · live",
    tone: "emerald" as const,
    items: [
      "Monorepo: frontend, Go API, Python AI service, migrations",
      "PostgreSQL persistence with a pooled connection and safe migrations",
      "Register, sign in and sign out with Argon2id password hashing",
      "Short-lived JWT sessions, refresh rotation and role-based access",
      "Candidate profiles, CV upload with text and skill extraction",
      "Recruiter job listings, job search, applications and the pipeline",
    ],
  },
  {
    label: "Next",
    tone: "violet" as const,
    items: [
      "AI-assisted CV parsing and skill extraction",
      "AI job matching and skill-gap analysis",
      "Recruitment analytics and workflow automation",
      "Email notifications and offer management",
    ],
  },
];

function SectionHeading({
  eyebrow,
  title,
  body,
}: {
  eyebrow: string;
  title: string;
  body: string;
}) {
  return (
    <div className="mx-auto mb-10 max-w-2xl text-center">
      <p className="text-xs font-semibold uppercase tracking-[0.2em] text-orbit-400">{eyebrow}</p>
      <h2 className="mt-3 text-3xl font-bold sm:text-4xl">{title}</h2>
      <p className="mt-3 text-slate-400">{body}</p>
    </div>
  );
}

export default function LandingPage() {
  return (
    <div className="min-h-screen">
      {/* ------------------------------------------------------------- header */}
      <header className="sticky top-0 z-30 border-b border-white/8 bg-ink-950/80 backdrop-blur">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 sm:px-6">
          <Logo />
          <nav className="hidden items-center gap-7 text-sm font-medium text-slate-400 md:flex" aria-label="Main">
            <a href="#features" className="transition hover:text-slate-100">
              Features
            </a>
            <a href="#roles" className="transition hover:text-slate-100">
              For candidates
            </a>
            <a href="#roadmap" className="transition hover:text-slate-100">
              Roadmap
            </a>
          </nav>
          <div className="flex items-center gap-2.5">
            <Link to="/login" className="btn-ghost px-3.5 py-2">
              Sign in
            </Link>
            <Link to="/register" className="btn-primary px-3.5 py-2">
              Get started
            </Link>
          </div>
        </div>
      </header>

      {/* --------------------------------------------------------------- hero */}
      <section className="relative overflow-hidden">
        <div className="mx-auto max-w-6xl px-4 pb-16 pt-16 sm:px-6 sm:pt-24">
          <div className="mx-auto max-w-3xl text-center">
            <Badge tone="violet" className="mb-5 px-3 py-1">
              <Sparkles className="h-3.5 w-3.5" aria-hidden="true" />
              Postgres and auth are live
            </Badge>
            <h1 className="text-4xl font-bold leading-[1.08] sm:text-6xl">
              Careers and hiring in{" "}
              <span className="bg-gradient-to-r from-orbit-400 via-orbit-300 to-halo-400 bg-clip-text text-transparent">
                the same orbit
              </span>
            </h1>
            <p className="mx-auto mt-5 max-w-2xl text-base leading-relaxed text-slate-400 sm:text-lg">
              TalentOrbit gives candidates a place to run their job search and gives recruiters a
              place to run their pipeline — with an AI-ready foundation underneath both.
            </p>
            <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
              <Link to="/register" className="btn-primary px-5 py-3">
                Create an account
                <ArrowRight className="h-4 w-4" aria-hidden="true" />
              </Link>
              <Link to="/candidate" className="btn-ghost px-5 py-3">
                <UserRound className="h-4 w-4" aria-hidden="true" />
                Candidate workspace
              </Link>
              <Link to="/recruiter" className="btn-ghost px-5 py-3">
                <Building2 className="h-4 w-4" aria-hidden="true" />
                Recruiter workspace
              </Link>
            </div>
            <p className="mt-4 text-xs text-slate-500">
              The workspaces are protected — you will be asked to sign in or create a free account
              first.
            </p>
          </div>

          {/* Preview strip: real routes, no dead controls. */}
          <div className="mx-auto mt-14 grid max-w-4xl gap-4 sm:grid-cols-3">
            {[
              {
                to: "/candidate",
                icon: UserRound,
                title: "Candidate overview",
                body: "Applications, interviews, profile completion and job matches.",
              },
              {
                to: "/recruiter",
                icon: Briefcase,
                title: "Recruiter overview",
                body: "Open jobs, applicants, interviews and pending reviews.",
              },
              {
                to: "/recruiter/pipeline",
                icon: Layers,
                title: "Pipeline health",
                body: "Sourced to hired, with stage-to-stage conversion.",
              },
            ].map(({ to, icon: Icon, title, body }) => (
              <Link
                key={to}
                to={to}
                className="panel panel-hover group p-5 text-left"
              >
                <span className="inline-flex h-10 w-10 items-center justify-center rounded-lg bg-orbit-500/12 text-orbit-300 ring-1 ring-orbit-500/30">
                  <Icon className="h-5 w-5" aria-hidden="true" />
                </span>
                <p className="mt-3 flex items-center gap-1.5 font-semibold text-slate-100">
                  {title}
                  <ArrowRight
                    className="h-4 w-4 text-slate-500 transition group-hover:translate-x-0.5 group-hover:text-orbit-300"
                    aria-hidden="true"
                  />
                </p>
                <p className="mt-1 text-sm text-slate-400">{body}</p>
              </Link>
            ))}
          </div>
        </div>
      </section>

      {/* ------------------------------------------------------------ features */}
      <section id="features" className="border-t border-white/8 bg-ink-900/40 py-16">
        <div className="mx-auto max-w-6xl px-4 sm:px-6">
          <SectionHeading
            eyebrow="What you get"
            title="A foundation built like a product"
            body="Everything here is real and runnable: no placeholder buttons, no fake API calls, no hard-coded secrets."
          />
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {features.map(({ icon: Icon, title, body }) => (
              <article key={title} className="panel panel-hover p-5">
                <span className="inline-flex h-10 w-10 items-center justify-center rounded-lg bg-white/5 text-orbit-300 ring-1 ring-white/10">
                  <Icon className="h-5 w-5" aria-hidden="true" />
                </span>
                <h3 className="mt-3 text-base font-semibold">{title}</h3>
                <p className="mt-1.5 text-sm leading-relaxed text-slate-400">{body}</p>
              </article>
            ))}
          </div>
        </div>
      </section>

      {/* ---------------------------------------------------------------- roles */}
      <section id="roles" className="py-16">
        <div className="mx-auto max-w-6xl px-4 sm:px-6">
          <SectionHeading
            eyebrow="Two sides of hiring"
            title="Pick your side of the market"
            body="Each role gets its own navigation, overview cards and workflows."
          />
          <div className="grid gap-5 lg:grid-cols-2">
            <div className="panel relative overflow-hidden p-6">
              <div className="absolute -right-16 -top-16 h-48 w-48 rounded-full bg-orbit-600/20 blur-3xl" aria-hidden="true" />
              <Badge tone="violet">For candidates</Badge>
              <h3 className="mt-4 text-xl font-semibold">Run your job search like a pro</h3>
              <ul className="mt-4 space-y-2.5 text-sm text-slate-400">
                {[
                  "Track every application and its stage",
                  "See interview counts and profile completion",
                  "Review recommended jobs with match scores",
                  "Keep skills and experience up to date",
                ].map((item) => (
                  <li key={item} className="flex gap-2.5">
                    <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-emerald-400" aria-hidden="true" />
                    {item}
                  </li>
                ))}
              </ul>
              <Link to="/candidate" className="btn-primary mt-6">
                Open candidate workspace
                <ArrowRight className="h-4 w-4" aria-hidden="true" />
              </Link>
            </div>

            <div className="panel relative overflow-hidden p-6">
              <div className="absolute -right-16 -top-16 h-48 w-48 rounded-full bg-halo-500/15 blur-3xl" aria-hidden="true" />
              <Badge tone="sky">For recruiters</Badge>
              <h3 className="mt-4 text-xl font-semibold">Move great candidates faster</h3>
              <ul className="mt-4 space-y-2.5 text-sm text-slate-400">
                {[
                  "Publish jobs and watch applicant flow",
                  "Review recent applicants with match scores",
                  "Monitor pipeline stages and conversion",
                  "Follow recruitment activity in one feed",
                ].map((item) => (
                  <li key={item} className="flex gap-2.5">
                    <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-sky-400" aria-hidden="true" />
                    {item}
                  </li>
                ))}
              </ul>
              <Link to="/recruiter" className="btn-primary mt-6">
                Open recruiter workspace
                <ArrowRight className="h-4 w-4" aria-hidden="true" />
              </Link>
            </div>
          </div>
        </div>
      </section>

      {/* ------------------------------------------------------------- roadmap */}
      <section id="roadmap" className="border-t border-white/8 bg-ink-900/40 py-16">
        <div className="mx-auto max-w-6xl px-4 sm:px-6">
          <SectionHeading
            eyebrow="Honest scope"
            title="What exists today, and what comes next"
            body="Authentication, PostgreSQL and the full hiring domain are live. AI-assisted parsing and ranking are deliberately not stubbed out — they simply are not here yet."
          />
          <div className="grid gap-5 md:grid-cols-2">
            {phases.map((phase) => (
              <div key={phase.label} className="panel p-6">
                <Badge tone={phase.tone}>{phase.label}</Badge>
                <ul className="mt-4 space-y-3">
                  {phase.items.map((item) => (
                    <li key={item} className="flex gap-3 text-sm text-slate-300">
                      <span
                        aria-hidden="true"
                        className={`mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full ${
                          phase.tone === "emerald" ? "bg-emerald-400" : "bg-orbit-400"
                        }`}
                      />
                      {item}
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* ----------------------------------------------------------------- cta */}
      <section className="py-16">
        <div className="mx-auto max-w-4xl px-4 sm:px-6">
          <div className="panel relative overflow-hidden p-8 text-center sm:p-12">
            <div className="absolute -left-20 top-0 h-56 w-56 rounded-full bg-orbit-600/25 blur-3xl" aria-hidden="true" />
            <div className="absolute -right-20 bottom-0 h-56 w-56 rounded-full bg-halo-500/15 blur-3xl" aria-hidden="true" />
            <div className="relative">
              <h2 className="text-2xl font-bold sm:text-3xl">Start exploring TalentOrbit</h2>
              <p className="mx-auto mt-3 max-w-xl text-sm text-slate-400 sm:text-base">
                The workspaces are protected. Create an account and the real API stores it, signs
                you in, and keeps your session across reloads.
              </p>
              <div className="mt-7 flex flex-wrap justify-center gap-3">
                <Link to="/register" className="btn-primary px-5 py-3">
                  Create an account
                  <ArrowRight className="h-4 w-4" aria-hidden="true" />
                </Link>
                <Link to="/login" className="btn-ghost px-5 py-3">
                  Sign in
                </Link>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* -------------------------------------------------------------- footer */}
      <footer className="border-t border-white/8 py-10">
        <div className="mx-auto flex max-w-6xl flex-col gap-8 px-4 sm:px-6 md:flex-row md:items-start md:justify-between">
          <div className="max-w-sm">
            <Logo />
            <p className="mt-3 text-sm leading-relaxed text-slate-500">
              Recruitment and career management platform. Profiles, CVs, job listings,
              applications and the hiring pipeline are backed by PostgreSQL on top of the React
              frontend, Go API and FastAPI service.
            </p>
          </div>
          <div className="grid grid-cols-2 gap-8 text-sm">
            <div>
              <p className="mb-3 font-semibold text-slate-200">Explore</p>
              <ul className="space-y-2 text-slate-500">
                <li><Link to="/candidate" className="transition hover:text-slate-300">Candidate workspace</Link></li>
                <li><Link to="/recruiter" className="transition hover:text-slate-300">Recruiter workspace</Link></li>
                <li><a href="#features" className="transition hover:text-slate-300">Features</a></li>
              </ul>
            </div>
            <div>
              <p className="mb-3 font-semibold text-slate-200">Account</p>
              <ul className="space-y-2 text-slate-500">
                <li><Link to="/login" className="transition hover:text-slate-300">Sign in</Link></li>
                <li><Link to="/register" className="transition hover:text-slate-300">Register</Link></li>
                <li>
                  <a href={`${API_BASE_URL}/api/v1/health`} className="transition hover:text-slate-300">
                    API health
                  </a>
                </li>
              </ul>
            </div>
          </div>
        </div>
        <div className="mx-auto mt-8 flex max-w-6xl flex-col gap-2 border-t border-white/6 px-4 pt-6 text-xs text-slate-600 sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <p>© {new Date().getFullYear()} TalentOrbit — profiles, CVs, jobs and applications.</p>
          <p className="flex items-center gap-1.5">
            <FileText className="h-3.5 w-3.5" aria-hidden="true" />
            Built with React, Go, FastAPI and PostgreSQL
          </p>
        </div>
      </footer>
    </div>
  );
}
