import { useEffect, useState } from "react";
import { NavLink, Outlet, useLocation } from "react-router-dom";
import {
  Briefcase,
  FileText,
  GitBranch,
  LayoutDashboard,
  LogOut,
  Menu,
  UserRound,
  Users,
  X,
  ArrowUpRight,
} from "lucide-react";
import type { LucideIcon } from "lucide-react";
import Logo from "../ui/Logo";
import Avatar from "../ui/Avatar";
import ApiStatusPill from "../ui/ApiStatusPill";
import { Badge } from "../ui/Badge";
import { cn } from "../../lib/cn";
import { useAuth } from "../../lib/auth";
import { candidateProfile, recruiterProfile } from "../../data/demo";

type Role = "candidate" | "recruiter";

interface NavItem {
  to: string;
  label: string;
  icon: LucideIcon;
  end?: boolean;
}

const NAV: Record<Role, NavItem[]> = {
  candidate: [
    { to: "/candidate", label: "Overview", icon: LayoutDashboard, end: true },
    { to: "/candidate/applications", label: "Applications", icon: FileText },
    { to: "/candidate/jobs", label: "Recommended jobs", icon: Briefcase },
    { to: "/candidate/profile", label: "Profile", icon: UserRound },
  ],
  recruiter: [
    { to: "/recruiter", label: "Overview", icon: LayoutDashboard, end: true },
    { to: "/recruiter/jobs", label: "Jobs", icon: Briefcase },
    { to: "/recruiter/candidates", label: "Candidates", icon: Users },
    { to: "/recruiter/pipeline", label: "Pipeline", icon: GitBranch },
  ],
};

const WORKSPACE_LABEL: Record<Role, string> = {
  candidate: "Candidate workspace",
  recruiter: "Recruiter workspace",
};

function NavLinks({ role, onNavigate }: { role: Role; onNavigate?: () => void }) {
  return (
    <nav className="flex flex-col gap-1" aria-label={WORKSPACE_LABEL[role]}>
      {NAV[role].map(({ to, label, icon: Icon, end }) => (
        <NavLink
          key={to}
          to={to}
          end={end}
          onClick={onNavigate}
          className={({ isActive }) =>
            cn(
              "group flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition",
              isActive
                ? "bg-orbit-500/15 text-white ring-1 ring-orbit-500/40"
                : "text-slate-400 hover:bg-white/5 hover:text-slate-100",
            )
          }
        >
          {({ isActive }) => (
            <>
              <Icon
                className={cn(
                  "h-4.5 w-4.5 shrink-0",
                  isActive ? "text-orbit-300" : "text-slate-500 group-hover:text-slate-300",
                )}
                aria-hidden="true"
              />
              {label}
            </>
          )}
        </NavLink>
      ))}
    </nav>
  );
}

function initialsOf(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
}

function SidebarFooter({ role }: { role: Role }) {
  const { user, signOut, pending } = useAuth();
  const name = user?.full_name ?? (role === "candidate" ? candidateProfile.name : recruiterProfile.name);
  const sub = user?.email ?? (role === "candidate" ? candidateProfile.headline : recruiterProfile.company);

  return (
    <div className="mt-auto space-y-3 border-t border-white/8 pt-4">
      <div className="flex items-center gap-3 px-1">
        <Avatar name={name} initials={initialsOf(name)} size="sm" />
        <div className="min-w-0">
          <p className="truncate text-sm font-semibold text-slate-100">{name}</p>
          <p className="truncate text-xs text-slate-500">{sub}</p>
        </div>
      </div>
      <button
        type="button"
        onClick={() => void signOut()}
        disabled={pending}
        className="flex w-full items-center justify-between rounded-lg border border-white/8 bg-white/3 px-3 py-2 text-xs font-medium text-slate-400 transition hover:border-white/15 hover:text-slate-200 disabled:cursor-not-allowed disabled:opacity-60"
      >
        {pending ? "Signing out…" : "Sign out"}
        <ArrowUpRight className="h-3.5 w-3.5" aria-hidden="true" />
      </button>
      <p className="px-1 text-[11px] leading-relaxed text-slate-600">
        Signed in as <span className="text-slate-500">{user?.role ?? role}</span>.
      </p>
    </div>
  );
}

/**
 * Shared layout for both dashboards: desktop sidebar, mobile drawer,
 * top bar with live API status, and the routed page content.
 */
export default function DashboardShell({ role }: { role: Role }) {
  const [drawerOpen, setDrawerOpen] = useState(false);
  const location = useLocation();
  const { user, signOut, pending } = useAuth();

  const displayName = user?.full_name ?? (role === "candidate" ? candidateProfile.name : recruiterProfile.name);
  const displayInitials = user ? initialsOf(user.full_name) : (role === "candidate" ? candidateProfile.initials : recruiterProfile.initials);

  // Close the mobile drawer whenever navigation happens.
  useEffect(() => {
    setDrawerOpen(false);
  }, [location.pathname]);

  // Prevent background scrolling while the drawer is open.
  useEffect(() => {
    document.body.style.overflow = drawerOpen ? "hidden" : "";
    return () => {
      document.body.style.overflow = "";
    };
  }, [drawerOpen]);

  const currentLabel =
    NAV[role].find((item) =>
      item.end ? location.pathname === item.to : location.pathname.startsWith(item.to),
    )?.label ?? "Overview";

  return (
    <div className="min-h-screen">
      {/* ---------------------------------------------------- desktop sidebar */}
      <aside className="fixed inset-y-0 left-0 z-30 hidden w-64 flex-col border-r border-white/8 bg-ink-900/85 px-4 py-5 backdrop-blur lg:flex">
        <Logo to={role === "candidate" ? "/candidate" : "/recruiter"} />
        <p className="mb-4 mt-6 px-3 text-[11px] font-semibold uppercase tracking-widest text-slate-500">
          {WORKSPACE_LABEL[role]}
        </p>
        <NavLinks role={role} />
        <SidebarFooter role={role} />
      </aside>

      {/* -------------------------------------------------------- mobile drawer */}
      {drawerOpen ? (
        <div className="fixed inset-0 z-40 lg:hidden" role="dialog" aria-modal="true" aria-label="Navigation">
          <div
            className="absolute inset-0 bg-ink-950/80 backdrop-blur-sm"
            onClick={() => setDrawerOpen(false)}
            aria-hidden="true"
          />
          <div className="absolute inset-y-0 left-0 flex w-72 max-w-[85vw] flex-col border-r border-white/10 bg-ink-900 px-4 py-5 shadow-2xl">
            <div className="mb-6 flex items-center justify-between">
              <Logo to={role === "candidate" ? "/candidate" : "/recruiter"} />
              <button
                type="button"
                onClick={() => setDrawerOpen(false)}
                aria-label="Close navigation"
                className="rounded-lg p-2 text-slate-400 transition hover:bg-white/6 hover:text-slate-100"
              >
                <X className="h-5 w-5" aria-hidden="true" />
              </button>
            </div>
            <p className="mb-3 px-3 text-[11px] font-semibold uppercase tracking-widest text-slate-500">
              {WORKSPACE_LABEL[role]}
            </p>
            <NavLinks role={role} onNavigate={() => setDrawerOpen(false)} />
            <SidebarFooter role={role} />
          </div>
        </div>
      ) : null}

      {/* ---------------------------------------------------------------- main */}
      <div className="lg:pl-64">
        <header className="sticky top-0 z-20 border-b border-white/8 bg-ink-950/85 backdrop-blur">
          <div className="flex h-14 items-center gap-3 px-4 sm:px-6">
            <button
              type="button"
              onClick={() => setDrawerOpen(true)}
              aria-label="Open navigation"
              className="rounded-lg p-2 text-slate-300 transition hover:bg-white/6 lg:hidden"
            >
              <Menu className="h-5 w-5" aria-hidden="true" />
            </button>

            <div className="flex items-center gap-2 lg:hidden">
              <Logo to={role === "candidate" ? "/candidate" : "/recruiter"} />
            </div>

            <p className="hidden text-sm font-medium text-slate-400 lg:block">
              {WORKSPACE_LABEL[role]}
              <span className="mx-2 text-slate-600">/</span>
              <span className="text-slate-200">{currentLabel}</span>
            </p>

            <div className="ml-auto flex items-center gap-2.5">
              <ApiStatusPill />
              <Badge tone="violet" className="hidden md:inline-flex">
                {user?.role === "recruiter" ? "Recruiter" : "Candidate"}
              </Badge>
              <Avatar name={displayName} initials={displayInitials} size="sm" />
              <button
                type="button"
                onClick={() => void signOut()}
                disabled={pending}
                aria-label="Sign out"
                title="Sign out"
                className="rounded-lg p-2 text-slate-400 transition hover:bg-white/6 hover:text-slate-100 disabled:cursor-not-allowed disabled:opacity-60"
              >
                <LogOut className="h-4 w-4" aria-hidden="true" />
              </button>
            </div>
          </div>
        </header>

        <main className="mx-auto w-full max-w-7xl px-4 py-6 sm:px-6 lg:px-8">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
