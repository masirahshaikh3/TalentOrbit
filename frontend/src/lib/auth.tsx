import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { Navigate, useLocation } from "react-router-dom";
import Spinner from "../components/ui/Spinner";
import {
  ApiError,
  fetchMe,
  homePathForRole,
  login as loginRequest,
  logout as logoutRequest,
  refreshSession,
  register as registerRequest,
  type AuthUser,
  type LoginInput,
  type RegisterInput,
} from "./api";

type Status = "loading" | "authenticated" | "anonymous";

interface AuthContextValue {
  /** Current session status. "loading" means the session is being restored. */
  status: Status;
  /** The signed-in account, or null when nobody is signed in. */
  user: AuthUser | null;
  /** True while a sign-in / sign-up / sign-out request is in flight. */
  pending: boolean;
  /** Sign in with an existing account. Throws `ApiError` on failure. */
  signIn: (input: LoginInput) => Promise<AuthUser>;
  /** Create an account and start a session. Throws `ApiError` on failure. */
  signUp: (input: RegisterInput) => Promise<AuthUser>;
  /** End the current session. Resolves even when the session already ended. */
  signOut: () => Promise<void>;
}

/**
 * Raw auth context. Exported so tests and the SSR smoke harness can supply a
 * known session; application code should use `useAuth()` instead.
 */
export const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<Status>("loading");
  const [user, setUser] = useState<AuthUser | null>(null);
  const [pending, setPending] = useState(false);
  const refreshInFlight = useRef(false);

  /**
   * Run an authenticated request; on an expired access token, transparently
   * refresh the session once and replay the request before giving up.
   */
  const withRefresh = useCallback(async <T,>(operation: () => Promise<T>): Promise<T> => {
    try {
      return await operation();
    } catch (error) {
      // Only a genuinely expired access token is worth retrying; a revoked or
      // absent session must fail immediately instead of probing /refresh.
      const expired = error instanceof ApiError && error.code === "token_expired";
      if (!expired || refreshInFlight.current) throw error;

      refreshInFlight.current = true;
      try {
        await refreshSession();
      } catch {
        throw error; // session is genuinely gone — surface the original error
      } finally {
        refreshInFlight.current = false;
      }
      return operation();
    }
  }, []);

  // Restore the session from the HttpOnly cookies when the app boots. An
  // expired access token triggers one silent refresh, so a reload a few
  // minutes after signing in keeps the user signed in.
  useEffect(() => {
    let cancelled = false;
    void (async () => {
      let restored: AuthUser | null = null;
      try {
        const { user: me } = await withRefresh(fetchMe);
        restored = me;
      } catch {
        // 401 is the normal "not signed in" answer; a network failure is
        // treated as anonymous too, but signing in will surface the real
        // error to the user.
        restored = null;
      }
      if (cancelled) return;
      setUser(restored);
      setStatus(restored ? "authenticated" : "anonymous");
    })();
    return () => {
      cancelled = true;
    };
  }, [withRefresh]);

  const signIn = useCallback(
    async (input: LoginInput): Promise<AuthUser> => {
      setPending(true);
      try {
        const { user: signedIn } = await loginRequest(input);
        setUser(signedIn);
        setStatus("authenticated");
        return signedIn;
      } finally {
        setPending(false);
      }
    },
    [],
  );

  const signUp = useCallback(async (input: RegisterInput): Promise<AuthUser> => {
    setPending(true);
    try {
      const { user: created } = await registerRequest(input);
      setUser(created);
      setStatus("authenticated");
      return created;
    } finally {
      setPending(false);
    }
  }, []);

  const signOut = useCallback(async (): Promise<void> => {
    setPending(true);
    try {
      await logoutRequest();
    } catch {
      // Even if the network call fails the local session must end, otherwise
      // the user would appear signed in with cookies that may already be gone.
    } finally {
      setUser(null);
      setStatus("anonymous");
      setPending(false);
    }
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({ status, user, pending, signIn, signUp, signOut }),
    [status, user, pending, signIn, signUp, signOut],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

/** Access the auth session. Must be used inside `AuthProvider`. */
export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used inside an <AuthProvider>");
  }
  return context;
}

/** Full-page loading state shown while the session is being restored. */
export function AuthLoading({ label = "Checking your session" }: { label?: string }) {
  return (
    <div className="flex min-h-screen items-center justify-center bg-ink-950">
      <Spinner label={label} />
    </div>
  );
}

/**
 * Guards a route: anonymous visitors are sent to /login, and accounts whose
 * role does not match the workspace are sent to their own dashboard.
 */
export function RequireAuth({ role, children }: { role?: "candidate" | "recruiter"; children: ReactNode }) {
  const { status, user } = useAuth();
  const location = useLocation();

  if (status === "loading") return <AuthLoading />;

  if (status === "anonymous" || !user) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  }

  if (role && user.role !== role) {
    // Someone signed in as a recruiter opening /candidate (or vice versa).
    return <Navigate to={homePathForRole(user.role)} replace />;
  }

  return <>{children}</>;
}

/** Sends already-authenticated visitors away from /login and /register. */
export function RedirectIfAuthenticated({ children }: { children: ReactNode }) {
  const { status, user } = useAuth();

  if (status === "loading") return <AuthLoading />;
  if (status === "authenticated" && user) {
    return <Navigate to={homePathForRole(user.role)} replace />;
  }
  return <>{children}</>;
}
