/**
 * Thin client for the TalentOrbit Go API.
 *
 * Every request carries `credentials: "include"` so the HttpOnly session
 * cookies set by the auth endpoints travel with it. Errors are normalised
 * into `ApiError` so forms can show the backend's own message verbatim —
 * a success is only ever reported after the API confirms one.
 */

// Base URL of the Go API, without a trailing slash.
//
// Development talks to the local Go server; a production build defaults to
// the page's own origin ("" → relative URLs) so the app and the API share one
// origin. That is what keeps the session cookies first-party: on two separate
// hosts under *.onrender.com they are cross-site, and mobile browsers block
// third-party cookies, which made every post-login request fail with 401.
// VITE_API_BASE_URL still overrides this for a split (two-service) deploy.
const rawBase =
  import.meta.env.VITE_API_BASE_URL ??
  (import.meta.env.DEV ? "http://localhost:8080" : "");

/** Base URL of the Go API, without a trailing slash. Empty means same-origin. */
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
    /** Either a flat `{field: message}` map or `{fields: {field: message}}`. */
    details?: Record<string, unknown>;
  };
}

/**
 * Normalise the backend's error details into a flat field→message map.
 *
 * Auth endpoints send `{field: "…"}` directly while the domain endpoints send
 * `{fields: {field: "…"}}`; forms only ever want the flat form.
 */
function flattenDetails(raw: Record<string, unknown> | undefined): Record<string, string> {
  if (!raw) return {};
  const source =
    typeof raw.fields === "object" && raw.fields !== null && !Array.isArray(raw.fields)
      ? (raw.fields as Record<string, unknown>)
      : raw;

  const out: Record<string, string> = {};
  for (const [key, value] of Object.entries(source)) {
    if (typeof value === "string") out[key] = value;
  }
  return out;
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

  // A FormData body must keep the browser's own Content-Type so it can emit
  // the multipart boundary; every other body is JSON.
  const isForm = typeof FormData !== "undefined" && body instanceof FormData;

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method,
      credentials: "include",
      signal,
      headers: {
        Accept: "application/json",
        ...(body !== undefined && !isForm ? { "Content-Type": "application/json" } : {}),
      },
      body: isForm ? (body as FormData) : body !== undefined ? JSON.stringify(body) : undefined,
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
      flattenDetails(envelope.error?.details),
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

// ---------------------------------------------------------- domain types ----

/** Pipeline stages an application can sit in, in funnel order. */
export type ApplicationStage = "applied" | "screening" | "interview" | "offer" | "rejected";

/** Lifecycle of a recruiter's job listing. */
export type JobStatus = "draft" | "open" | "closed";

export type WorkMode = "Remote" | "Hybrid" | "On-site";
export type EmploymentType = "Full-time" | "Part-time" | "Contract" | "Internship";
export type ExperienceLevel = "Junior" | "Mid" | "Senior" | "Lead";

/** One step of the profile completion checklist. */
export interface CompletionItem {
  key: string;
  label: string;
  done: boolean;
}

export interface ProfileCompletion {
  percent: number;
  items: CompletionItem[];
}

export interface CandidateProfile {
  headline: string;
  summary: string;
  location: string;
  portfolio_url: string;
  open_to_work: boolean;
  desired_roles: string[];
  work_mode: string;
  notice_period: string;
  salary_min: number | null;
  salary_max: number | null;
  salary_currency: string;
  updated_at: string;
}

export interface ExperienceEntry {
  id: number;
  role: string;
  company: string;
  location: string;
  start_date: string;
  end_date: string;
  is_current: boolean;
  highlights: string[];
  sort_order: number;
}

export interface EducationEntry {
  id: number;
  institution: string;
  degree: string;
  field_of_study: string;
  start_date: string;
  end_date: string;
  description: string;
  sort_order: number;
}

/** A skill held by a candidate; `source` tells manual entries from CV-parsed ones. */
export interface SkillEntry {
  id: number;
  name: string;
  source: "manual" | "cv";
  proficiency: number | null;
}

export interface ProfilePayload {
  profile: CandidateProfile;
  experience: ExperienceEntry[];
  education: EducationEntry[];
  skills: SkillEntry[];
  cv_count: number;
  completion: ProfileCompletion;
}

export interface ProfileInput {
  headline: string;
  summary: string;
  location: string;
  portfolio_url: string;
  open_to_work: boolean;
  desired_roles: string[];
  work_mode: string;
  notice_period: string;
  salary_min: number | null;
  salary_max: number | null;
  salary_currency: string;
}

export interface ExperienceInput {
  role: string;
  company: string;
  location: string;
  start_date: string;
  end_date: string;
  is_current: boolean;
  highlights: string[];
}

export interface EducationInput {
  institution: string;
  degree: string;
  field_of_study: string;
  start_date: string;
  end_date: string;
  description: string;
}

export interface CV {
  id: number;
  original_name: string;
  mime_type: string;
  size_bytes: number;
  extraction_status: "pending" | "complete" | "failed";
  extraction_error?: string;
  extracted_at: string | null;
  created_at: string;
  snippet?: string;
}

/** A skill attached to a job listing. */
export interface JobSkill {
  name: string;
}

export interface Job {
  id: number;
  company: string;
  title: string;
  description: string;
  requirements: string[];
  location: string;
  work_mode: WorkMode | string;
  employment_type: EmploymentType | string;
  experience_level: ExperienceLevel | string;
  salary_min: number | null;
  salary_max: number | null;
  salary_currency: string;
  status: JobStatus;
  published_at: string | null;
  created_at: string;
  updated_at: string;
  skills: JobSkill[];
  applicants: number;
  owner_name?: string;
}

/** A job as a candidate sees it: plus their own match and application state. */
export interface JobDetail extends Job {
  has_applied: boolean;
  /** Share of the listing's required skills the candidate holds; null when the
   * listing specifies none. */
  match_score: number | null;
}

export interface JobInput {
  company: string;
  title: string;
  description: string;
  requirements: string[];
  location: string;
  work_mode: string;
  employment_type: string;
  experience_level: string;
  salary_min: number | null;
  salary_max: number | null;
  salary_currency: string;
  skills: string[];
}

export interface Application {
  id: number;
  status: ApplicationStage;
  cover_note: string;
  applied_at: string;
  updated_at: string;
  job_id: number;
  job_title: string;
  job_company: string;
  job_location: string;
  job_status: JobStatus;
  candidate_id: number;
  candidate_name: string;
  candidate_email: string;
  cv_id: number | null;
  cv_name: string;
  skills: JobSkill[];
}

export interface JobSearch {
  query?: string;
  location?: string;
  work_mode?: string;
  employment_type?: string;
  experience?: string;
  skills?: string;
  limit?: number;
  offset?: number;
}

export interface StageCount {
  stage: ApplicationStage;
  count: number;
  conversion: number | null;
}

export interface ActivityEvent {
  kind: "applied" | "status_changed" | string;
  actor_name: string;
  from_status: string;
  to_status: string;
  job_title: string;
  candidate_name: string;
  created_at: string;
}

/** Everyone who applied to one of the recruiter's listings. */
export interface TalentCandidate {
  candidate_id: number;
  name: string;
  email: string;
  job_title: string;
  status: ApplicationStage;
  applied_at: string;
  skills: JobSkill[];
  application_id: number;
}

export interface CandidateDashboard {
  completion: ProfileCompletion;
  counts: Record<string, number>;
  recent_applications: Application[];
  recommended_jobs: JobDetail[];
}

export interface RecruiterDashboard {
  counts: Record<string, number>;
  stages: StageCount[];
  recent_applicants: Application[];
  recent_activity: ActivityEvent[];
  latest_jobs: Job[];
}

/** Build a query string, dropping empty values so URLs stay readable. */
function queryString(params: Record<string, string | number | undefined>): string {
  const search = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined || value === "") continue;
    search.set(key, String(value));
  }
  const encoded = search.toString();
  return encoded ? `?${encoded}` : "";
}

// -------------------------------------------------------- candidate API ----

/** `GET /api/v1/candidate/profile` — profile, entries, skills and completion. */
export function fetchProfile(): Promise<ProfilePayload> {
  return apiFetch<ProfilePayload>("/api/v1/candidate/profile");
}

/** `PUT /api/v1/candidate/profile` — replaces the caller's profile row. */
export function saveProfile(input: ProfileInput): Promise<{ profile: CandidateProfile }> {
  return apiFetch<{ profile: CandidateProfile }>("/api/v1/candidate/profile", {
    method: "PUT",
    body: input,
  });
}

export function createExperience(input: ExperienceInput): Promise<{ experience: ExperienceEntry }> {
  return apiFetch("/api/v1/candidate/profile/experience", { method: "POST", body: input });
}

export function updateExperience(
  id: number,
  input: ExperienceInput,
): Promise<{ experience: ExperienceEntry }> {
  return apiFetch(`/api/v1/candidate/profile/experience/${id}`, { method: "PUT", body: input });
}

export function deleteExperience(id: number): Promise<void> {
  return apiFetch<void>(`/api/v1/candidate/profile/experience/${id}`, { method: "DELETE" });
}

export function createEducation(input: EducationInput): Promise<{ education: EducationEntry }> {
  return apiFetch("/api/v1/candidate/profile/education", { method: "POST", body: input });
}

export function updateEducation(
  id: number,
  input: EducationInput,
): Promise<{ education: EducationEntry }> {
  return apiFetch(`/api/v1/candidate/profile/education/${id}`, { method: "PUT", body: input });
}

export function deleteEducation(id: number): Promise<void> {
  return apiFetch<void>(`/api/v1/candidate/profile/education/${id}`, { method: "DELETE" });
}

export function fetchSkills(): Promise<{ skills: SkillEntry[] }> {
  return apiFetch("/api/v1/candidate/skills");
}

export function addSkill(name: string, proficiency?: number): Promise<{ skill: SkillEntry }> {
  return apiFetch("/api/v1/candidate/skills", {
    method: "POST",
    body: { name, ...(proficiency !== undefined ? { proficiency } : {}) },
  });
}

export function updateSkill(
  id: number,
  proficiency: number | null,
): Promise<{ skill: SkillEntry }> {
  return apiFetch(`/api/v1/candidate/skills/${id}`, { method: "PUT", body: { proficiency } });
}

export function removeSkill(id: number): Promise<void> {
  return apiFetch<void>(`/api/v1/candidate/skills/${id}`, { method: "DELETE" });
}

export function fetchCVs(): Promise<{ cvs: CV[] }> {
  return apiFetch("/api/v1/candidate/cvs");
}

export function fetchCV(id: number): Promise<{ cv: CV; extracted_text: string }> {
  return apiFetch(`/api/v1/candidate/cvs/${id}`);
}

/** Upload a CV; the response lists the skills recognised in the document. */
export function uploadCV(file: File): Promise<{ cv: CV; extracted_skills: string[] }> {
  const form = new FormData();
  form.append("file", file);
  // No Content-Type here: the browser must add its own multipart boundary.
  return apiFetch("/api/v1/candidate/cvs", { method: "POST", body: form });
}

export function deleteCV(id: number): Promise<void> {
  return apiFetch<void>(`/api/v1/candidate/cvs/${id}`, { method: "DELETE" });
}

/** URL of the original document; a top-level navigation carries the cookies. */
export function cvDownloadURL(id: number): string {
  return `${API_BASE_URL}/api/v1/candidate/cvs/${id}/download`;
}

/** `GET /api/v1/candidate/jobs` — the open job board with filters. */
export function searchJobs(params: JobSearch = {}): Promise<{
  jobs: JobDetail[];
  total: number;
  limit: number;
  offset: number;
}> {
  return apiFetch(`/api/v1/candidate/jobs${queryString({ ...params })}`);
}

export function fetchJob(id: number): Promise<{ job: JobDetail }> {
  return apiFetch(`/api/v1/candidate/jobs/${id}`);
}

export function applyToJob(
  id: number,
  input: { cv_id?: number | null; cover_note: string },
): Promise<{ application: Application }> {
  return apiFetch(`/api/v1/candidate/jobs/${id}/apply`, { method: "POST", body: input });
}

export function fetchMyApplications(status?: ApplicationStage): Promise<{
  applications: Application[];
}> {
  return apiFetch(`/api/v1/candidate/applications${queryString({ status })}`);
}

export function fetchCandidateDashboard(): Promise<CandidateDashboard> {
  return apiFetch("/api/v1/candidate/dashboard");
}

// ------------------------------------------------------- recruiter API -----

export function fetchRecruiterJobs(status?: JobStatus): Promise<{ jobs: Job[] }> {
  return apiFetch(`/api/v1/recruiter/jobs${queryString({ status })}`);
}

export function createJob(input: JobInput): Promise<{ job: Job }> {
  return apiFetch("/api/v1/recruiter/jobs", { method: "POST", body: input });
}

export function updateJob(id: number, input: JobInput): Promise<{ job: Job }> {
  return apiFetch(`/api/v1/recruiter/jobs/${id}`, { method: "PUT", body: input });
}

export function publishJob(id: number): Promise<{ job: Job }> {
  return apiFetch(`/api/v1/recruiter/jobs/${id}/publish`, { method: "POST", body: {} });
}

export function closeJob(id: number): Promise<{ job: Job }> {
  return apiFetch(`/api/v1/recruiter/jobs/${id}/close`, { method: "POST", body: {} });
}

export function fetchJobApplications(
  jobId: number,
  status?: ApplicationStage,
): Promise<{ applications: Application[] }> {
  return apiFetch(`/api/v1/recruiter/jobs/${jobId}/applications${queryString({ status })}`);
}

export function fetchApplications(params: {
  status?: ApplicationStage;
  job_id?: number;
  query?: string;
  limit?: number;
} = {}): Promise<{ applications: Application[] }> {
  return apiFetch(`/api/v1/recruiter/applications${queryString({ ...params })}`);
}

export function updateApplicationStatus(
  id: number,
  status: ApplicationStage,
): Promise<{ application: Application }> {
  return apiFetch(`/api/v1/recruiter/applications/${id}`, { method: "PATCH", body: { status } });
}

export function fetchTalentPool(query?: string): Promise<{ candidates: TalentCandidate[] }> {
  return apiFetch(`/api/v1/recruiter/candidates${queryString({ query })}`);
}

export function fetchPipeline(): Promise<{ stages: StageCount[]; total: number }> {
  return apiFetch("/api/v1/recruiter/pipeline");
}

export function fetchRecruiterDashboard(): Promise<RecruiterDashboard> {
  return apiFetch("/api/v1/recruiter/dashboard");
}
