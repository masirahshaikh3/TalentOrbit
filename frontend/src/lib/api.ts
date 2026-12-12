/**
 * Thin client for the TalentOrbit Go API.
 *
 * Every request carries `credentials: "include"` so the HttpOnly session
 * cookies set by the auth endpoints travel with it. Errors are normalised
 * into `ApiError` so forms can show the backend's own message verbatim —
 * a success is only ever reported after the API confirms one.
 */

const rawBase = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";

/** Base URL of the Go API, without a trailing slash. */
export const API_BASE_URL = rawBase.replace(/\/+$/, "");

/** The only browser origin allowed to call the API in local development. */
const DEV_ORIGIN = "http://localhost:5173";

export interface HealthPayload {
  status: string;
  service?: string;
  api_version?: string;
  version?: string;
  time?: string;
}

/** A user account as returned by the auth endpoints. */
export interface AuthUser {
  id: number;
  role: "candidate" | "recruiter";
  full_name: string;
  email: string;
  email_verified: boolean;
  created_at: string;
  last_login_at?: string;
}

/** Response of register / login / refresh. */
export interface AuthPayload {
  user: AuthUser;
  /** Access-token lifetime in seconds. */
  expires_in: number;
}

/** Structured error raised by the API (or by the network layer itself). */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly details: Record<string, string>;

  constructor(status: number, code: string, message: string, details: Record<string, string> = {}) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
  }

  /** Field-level message for a form input, when the API supplied one. */
  field(name: string): string | undefined {
    return this.details[name];
  }
}

/** Extract a human-readable message from any thrown value. */
export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message;
  if (error instanceof Error) return error.message;
  return "Something went wrong. Please try again.";
}

interface ErrorEnvelope {
  error?: {
    code?: string;
    message?: string;
    details?: Record<string, string>;
  };
}

interface ApiFetchOptions {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  signal?: AbortSignal;
}

/**
 * Perform a JSON request against the API.
 *
 * Cookies are always sent (`credentials: "include"`), and the browser's own
 * `Origin` header is what the backend validates for CSRF — never spoofed.
 * A non-2xx response throws `ApiError` carrying the backend's message.
 */
export async function apiFetch<T>(path: string, options: ApiFetchOptions = {}): Promise<T> {
  const { method = "GET", body, signal } = options;

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method,
      credentials: "include",
      signal,
      headers: {
        Accept: "application/json",
        ...(body !== undefined ? { "Content-Type": "application/json" } : {}),
      },
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw error;
    throw new ApiError(0, "network_error", "Could not reach the TalentOrbit API. Is the server running?");
  }

  if (response.status === 204) {
    return undefined as T;
  }

  const text = await response.text();
  let payload: unknown = undefined;
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = undefined;
    }
  }

  if (!response.ok) {
    const envelope = (payload ?? {}) as ErrorEnvelope;
    throw new ApiError(
      response.status,
      envelope.error?.code ?? `http_${response.status}`,
      envelope.error?.message ?? `The request failed (HTTP ${response.status}).`,
      envelope.error?.details ?? {},
    );
  }

  return payload as T;
}

/** Probe `GET /api/v1/health` with a hard timeout. */
export async function fetchApiHealth(timeoutMs = 4000): Promise<HealthPayload> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    const payload = await apiFetch<HealthPayload>("/api/v1/health", { signal: controller.signal });
    if (payload.status !== "ok") {
      throw new Error("API reported a non-ok status");
    }
    return payload;
  } finally {
    clearTimeout(timer);
  }
}

// ------------------------------------------------------------- auth API ----

export interface RegisterInput {
  fullName: string;
  email: string;
  password: string;
  confirmPassword: string;
  role: "candidate" | "recruiter";
}

export interface LoginInput {
  email: string;
  password: string;
}

/** `POST /api/v1/auth/register` — creates the account and starts a session. */
export function register(input: RegisterInput): Promise<AuthPayload> {
  return apiFetch<AuthPayload>("/api/v1/auth/register", {
    method: "POST",
    body: {
      full_name: input.fullName.trim(),
      email: input.email.trim(),
      password: input.password,
      confirm_password: input.confirmPassword,
      role: input.role,
    },
  });
}

/** `POST /api/v1/auth/login` — starts a session for an existing account. */
export function login(input: LoginInput): Promise<AuthPayload> {
  return apiFetch<AuthPayload>("/api/v1/auth/login", {
    method: "POST",
    body: { email: input.email.trim(), password: input.password },
  });
}

/** `POST /api/v1/auth/logout` — revokes the session and clears cookies. */
export function logout(): Promise<void> {
  return apiFetch<void>("/api/v1/auth/logout", { method: "POST" });
}

/** `GET /api/v1/auth/me` — returns the account behind the session cookie. */
export function fetchMe(): Promise<{ user: AuthUser }> {
  return apiFetch<{ user: AuthUser }>("/api/v1/auth/me");
}

/** `POST /api/v1/auth/refresh` — rotates the refresh token, renews cookies. */
export function refreshSession(): Promise<AuthPayload> {
  return apiFetch<AuthPayload>("/api/v1/auth/refresh", { method: "POST" });
}

/** Path a user lands on after authenticating, based on their account type. */
export function homePathForRole(role: AuthUser["role"]): string {
  return role === "recruiter" ? "/recruiter" : "/candidate";
}

/** Origin used only for build-time checks; requests rely on the real one. */
export const ALLOWED_DEV_ORIGIN = DEV_ORIGIN;
