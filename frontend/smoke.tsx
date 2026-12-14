/* SSR smoke test — renders every route and fails on runtime errors.
 *
 * Protected routes need a session, so the harness supplies one directly
 * through AuthContext (no network involved). Public routes are rendered
 * anonymously, exactly as a first-time visitor would see them.
 */
import { renderToString } from "react-dom/server";
import { MemoryRouter } from "react-router-dom";
import { AppRoutes } from "./src/App";
import { AuthContext, type AuthContextValue } from "./src/lib/auth";
import type { AuthUser } from "./src/lib/api";

const anonymous: AuthContextValue = {
  status: "anonymous",
  user: null,
  pending: false,
  signIn: async () => {
    throw new Error("not available in smoke test");
  },
  signUp: async () => {
    throw new Error("not available in smoke test");
  },
  signOut: async () => {},
};

function signedIn(role: "candidate" | "recruiter", name: string, email: string): AuthContextValue {
  const user: AuthUser = {
    id: 1,
    role,
    full_name: name,
    email,
    email_verified: false,
    created_at: "2026-01-01T00:00:00Z",
  };
  return {
    status: "authenticated",
    user,
    pending: false,
    signIn: async () => user,
    signUp: async () => user,
    signOut: async () => {},
  };
}

const candidate = signedIn("candidate", "Ada Lovelace", "ada@example.com");
const recruiter = signedIn("recruiter", "Grace Hopper", "grace@example.com");

const routes: Array<[path: string, expect: string, session: AuthContextValue]> = [
  ["/", "TalentOrbit", anonymous],
  ["/login", "Sign in", anonymous],
  ["/register", "Create your TalentOrbit account", anonymous],
  ["/candidate", "Good morning", candidate],
  ["/candidate/applications", "Applications", candidate],
  ["/candidate/jobs", "Recommended jobs", candidate],
  // Under renderToString the fetch effect never runs, so the detail page
  // must render its loading state instead of crashing on missing data.
  ["/candidate/jobs/7", "Loading job", candidate],
  ["/candidate/profile", "Profile", candidate],
  ["/recruiter", "Good morning", recruiter],
  ["/recruiter/jobs", "All jobs", recruiter],
  ["/recruiter/candidates", "Talent pool", recruiter],
  // The funnel only renders once the API responds, which never happens under
  // renderToString — the page must instead show its loading state.
  ["/recruiter/pipeline", "Recruitment pipeline", recruiter],
  ["/does-not-exist", "404", anonymous],
];

let failures = 0;
for (const [path, expected, session] of routes) {
  try {
    const html = renderToString(
      <AuthContext.Provider value={session}>
        <MemoryRouter initialEntries={[path]}>
          <AppRoutes />
        </MemoryRouter>
      </AuthContext.Provider>,
    );
    if (!html.includes(expected)) {
      throw new Error(`rendered HTML is missing "${expected}"`);
    }
    console.log(`OK   ${path}`);
  } catch (error) {
    failures += 1;
    console.error(`FAIL ${path}: ${(error as Error).message}`);
  }
}

// Access control must actually block the mismatched role. React Router's
// <Navigate> defers to an effect, which never runs under renderToString, so
// an SSR guard renders nothing at all — the proof is that the protected
// workspace's own content is absent from the output.
const guards: Array<[path: string, session: AuthContextValue, forbidden: string]> = [
  ["/candidate", recruiter, "Candidate workspace"],
  ["/recruiter", candidate, "Recruiter workspace"],
];

for (const [path, session, forbidden] of guards) {
  try {
    const html = renderToString(
      <AuthContext.Provider value={session}>
        <MemoryRouter initialEntries={[path]}>
          <AppRoutes />
        </MemoryRouter>
      </AuthContext.Provider>,
    );
    if (html.includes(forbidden)) {
      throw new Error(`role ${session.user?.role} was allowed to render "${forbidden}"`);
    }
    console.log(`OK   guard ${path} blocks ${session.user?.role}`);
  } catch (error) {
    failures += 1;
    console.error(`FAIL guard ${path}: ${(error as Error).message}`);
  }
}

if (failures > 0) {
  console.error(`${failures} route(s) failed`);
  process.exit(1);
}
console.log(`All ${routes.length + guards.length} checks passed`);
