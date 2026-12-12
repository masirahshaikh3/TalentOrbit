import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import { ArrowLeft, CheckCircle2, Radar, ShieldCheck } from "lucide-react";
import Logo from "../ui/Logo";

const points = [
  "Role-aware workspaces for candidates and recruiters",
  "Argon2id password hashing and short-lived JWT sessions",
  "PostgreSQL with checksummed migrations and a pooled connection",
  "Structured API errors, request IDs, CORS and CSRF protection",
];

/**
 * Two-column layout for login and registration: brand panel on the left,
 * the actual form slot on the right.
 */
export default function AuthShell({
  title,
  subtitle,
  children,
  footer,
}: {
  title: string;
  subtitle: string;
  children: ReactNode;
  footer: ReactNode;
}) {
  return (
    <div className="min-h-screen lg:grid lg:grid-cols-[1.05fr_1fr]">
      {/* ------------------------------------------------------------ brand */}
      <section className="relative hidden overflow-hidden border-r border-white/8 bg-ink-900/60 p-10 lg:flex lg:flex-col">
        <div className="absolute -left-24 -top-24 h-72 w-72 rounded-full bg-orbit-600/25 blur-3xl" aria-hidden="true" />
        <div className="absolute -right-24 bottom-0 h-72 w-72 rounded-full bg-halo-500/15 blur-3xl" aria-hidden="true" />

        <div className="relative">
          <Logo />
        </div>

        <div className="relative mt-auto max-w-md">
          <h1 className="text-3xl font-bold leading-tight">
            Welcome to the TalentOrbit <span className="text-orbit-400">foundation</span>
          </h1>
          <p className="mt-3 text-sm leading-relaxed text-slate-400">
            Phase 2 ships real authentication on top of the foundation: accounts are stored in
            PostgreSQL, passwords are hashed with Argon2id, and sessions live in HttpOnly cookies
            the API can revoke.
          </p>
          <ul className="mt-6 space-y-3">
            {points.map((point) => (
              <li key={point} className="flex items-start gap-2.5 text-sm text-slate-300">
                <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-emerald-400" aria-hidden="true" />
                {point}
              </li>
            ))}
          </ul>
        </div>

        <div className="relative mt-8 flex items-center gap-4 text-xs text-slate-500">
          <span className="inline-flex items-center gap-1.5">
            <ShieldCheck className="h-3.5 w-3.5" aria-hidden="true" />
            No secrets in code
          </span>
          <span className="inline-flex items-center gap-1.5">
            <Radar className="h-3.5 w-3.5" aria-hidden="true" />
            Live API health checks
          </span>
        </div>
      </section>

      {/* ------------------------------------------------------------- form */}
      <main className="flex min-h-screen flex-col px-4 py-8 sm:px-8 lg:px-12">
        <div className="flex items-center justify-between lg:justify-end">
          <div className="lg:hidden">
            <Logo />
          </div>
          <Link
            to="/"
            className="inline-flex items-center gap-1.5 text-sm text-slate-400 transition hover:text-slate-200"
          >
            <ArrowLeft className="h-4 w-4" aria-hidden="true" />
            Back home
          </Link>
        </div>

        <div className="mx-auto flex w-full max-w-md flex-1 flex-col justify-center py-10">
          <h2 className="text-2xl font-bold">{title}</h2>
          <p className="mt-1.5 text-sm text-slate-400">{subtitle}</p>
          <div className="mt-7">{children}</div>
        </div>

        <div className="mx-auto w-full max-w-md text-sm text-slate-500">{footer}</div>
      </main>
    </div>
  );
}
