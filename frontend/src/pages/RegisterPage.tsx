import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Building2, UserRound, UserPlus } from "lucide-react";
import AuthShell from "../components/auth/AuthShell";
import { FormNotice, PasswordField, TextField } from "../components/auth/fields";
import Spinner from "../components/ui/Spinner";
import { ApiError, errorMessage, homePathForRole } from "../lib/api";
import { useAuth } from "../lib/auth";
import { cn } from "../lib/cn";

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;

type Role = "candidate" | "recruiter";
type FieldErrors = Partial<
  Record<"fullName" | "email" | "password" | "confirmPassword" | "terms" | "role", string>
>;

export default function RegisterPage() {
  const { signUp, pending } = useAuth();
  const navigate = useNavigate();

  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [role, setRole] = useState<Role>("candidate");
  const [acceptedTerms, setAcceptedTerms] = useState(false);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  function validate(): FieldErrors {
    const next: FieldErrors = {};
    const trimmedName = fullName.trim();
    const trimmedEmail = email.trim();

    if (!trimmedName) next.fullName = "Full name is required.";
    else if (trimmedName.length < 2) next.fullName = "Name must be at least 2 characters.";
    else if (trimmedName.length > 120) next.fullName = "Name must be at most 120 characters.";

    if (!trimmedEmail) next.email = "Email is required.";
    else if (!EMAIL_RE.test(trimmedEmail)) next.email = "Enter a valid email address.";

    if (!password) next.password = "Password is required.";
    else if (password.length < 8) next.password = "Use at least 8 characters.";
    else if (!/[a-zA-Z]/.test(password) || !/[0-9]/.test(password)) {
      next.password = "Include at least one letter and one number.";
    }

    if (!confirmPassword) next.confirmPassword = "Confirm your password.";
    else if (confirmPassword !== password) next.confirmPassword = "Passwords do not match.";

    if (!acceptedTerms) next.terms = "You must accept the terms to continue.";

    if (!role || (role !== "candidate" && role !== "recruiter")) {
      next.role = "Choose either a candidate or recruiter account.";
    }

    return next;
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;

    setFormError(null);
    const found = validate();
    setErrors(found);
    if (Object.keys(found).length > 0) return;

    try {
      const user = await signUp({
        fullName,
        email,
        password,
        confirmPassword,
        role,
      });
      // The API confirmed the account, so the session is real — go to its home.
      navigate(homePathForRole(user.role), { replace: true });
    } catch (error) {
      if (error instanceof ApiError) {
        const next: FieldErrors = {};
        if (error.field("full_name")) next.fullName = error.field("full_name");
        if (error.field("email")) next.email = error.field("email");
        if (error.field("password")) next.password = error.field("password");
        if (error.field("confirm_password")) next.confirmPassword = error.field("confirm_password");
        if (error.field("role")) next.role = error.field("role");
        if (Object.keys(next).length > 0) setErrors(next);
        setFormError(error.message);
      } else {
        setFormError(errorMessage(error));
      }
    }
  }

  const roleOptions: Array<{ id: Role; label: string; description: string; icon: typeof UserRound }> = [
    { id: "candidate", label: "I'm looking for a job", description: "Track applications and matches", icon: UserRound },
    { id: "recruiter", label: "I'm hiring", description: "Post jobs and review candidates", icon: Building2 },
  ];

  return (
    <AuthShell
      title="Create your TalentOrbit account"
      subtitle="Pick a workspace and set up your profile in under a minute."
      footer={
        <p>
          Already registered?{" "}
          <Link to="/login" className="font-semibold text-orbit-400 hover:text-orbit-300">
            Sign in
          </Link>
        </p>
      }
    >
      <form onSubmit={handleSubmit} noValidate className="space-y-4">
        <fieldset>
          <legend className="label">Account type</legend>
          <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
            {roleOptions.map(({ id, label, description, icon: Icon }) => (
              <button
                key={id}
                type="button"
                onClick={() => {
                  setRole(id);
                  setFormError(null);
                  if (errors.role) setErrors((prev) => ({ ...prev, role: undefined }));
                }}
                aria-pressed={role === id}
                className={cn(
                  "rounded-lg border px-3.5 py-3 text-left transition",
                  role === id
                    ? "border-orbit-500/60 bg-orbit-500/12 ring-2 ring-orbit-500/25"
                    : "border-white/10 bg-ink-950/60 hover:border-white/25",
                )}
              >
                <Icon
                  className={cn("h-4 w-4", role === id ? "text-orbit-300" : "text-slate-500")}
                  aria-hidden="true"
                />
                <span className="mt-2 block text-sm font-semibold text-slate-100">{label}</span>
                <span className="mt-0.5 block text-xs text-slate-500">{description}</span>
              </button>
            ))}
          </div>
          {errors.role ? (
            <p role="alert" className="mt-1.5 text-xs font-medium text-rose-300">
              {errors.role}
            </p>
          ) : null}
        </fieldset>

        <TextField
          label="Full name"
          name="fullName"
          autoComplete="name"
          placeholder="Alex Doe"
          value={fullName}
          onChange={(event) => {
            setFullName(event.target.value);
            setFormError(null);
            if (errors.fullName) setErrors((prev) => ({ ...prev, fullName: undefined }));
          }}
          error={errors.fullName}
        />

        <TextField
          label="Email address"
          type="email"
          name="email"
          autoComplete="email"
          placeholder="you@company.com"
          value={email}
          onChange={(event) => {
            setEmail(event.target.value);
            setFormError(null);
            if (errors.email) setErrors((prev) => ({ ...prev, email: undefined }));
          }}
          error={errors.email}
        />

        <PasswordField
          label="Password"
          name="password"
          autoComplete="new-password"
          placeholder="••••••••"
          hint="At least 8 characters with one letter and one number."
          value={password}
          onChange={(event) => {
            setPassword(event.target.value);
            setFormError(null);
            if (errors.password) setErrors((prev) => ({ ...prev, password: undefined }));
          }}
          error={errors.password}
        />

        <PasswordField
          label="Confirm password"
          name="confirmPassword"
          autoComplete="new-password"
          placeholder="••••••••"
          value={confirmPassword}
          onChange={(event) => {
            setConfirmPassword(event.target.value);
            setFormError(null);
            if (errors.confirmPassword) setErrors((prev) => ({ ...prev, confirmPassword: undefined }));
          }}
          error={errors.confirmPassword}
        />

        <div>
          <label className="flex cursor-pointer items-start gap-2.5 text-sm text-slate-400">
            <input
              type="checkbox"
              checked={acceptedTerms}
              onChange={(event) => {
                setAcceptedTerms(event.target.checked);
                setFormError(null);
                if (errors.terms) setErrors((prev) => ({ ...prev, terms: undefined }));
              }}
              className="mt-0.5 h-4 w-4 shrink-0 rounded border-white/20 bg-ink-950 accent-orbit-500"
            />
            <span>
              I agree to the terms of service and acknowledge that my account details are stored
              securely on the TalentOrbit server.
            </span>
          </label>
          {errors.terms ? (
            <p role="alert" className="mt-1.5 text-xs font-medium text-rose-300">
              {errors.terms}
            </p>
          ) : null}
        </div>

        {formError ? (
          <FormNotice tone="error" title="Could not create your account">
            <p>{formError}</p>
          </FormNotice>
        ) : null}

        <button
          type="submit"
          disabled={pending}
          className="btn-primary w-full py-3 disabled:cursor-not-allowed disabled:opacity-60"
        >
          {pending ? (
            <Spinner label="Creating your account…" />
          ) : (
            <>
              <UserPlus className="h-4 w-4" aria-hidden="true" />
              Create account
            </>
          )}
        </button>
      </form>
    </AuthShell>
  );
}
