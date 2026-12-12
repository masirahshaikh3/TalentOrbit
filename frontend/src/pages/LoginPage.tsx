import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Lock, Mail } from "lucide-react";
import AuthShell from "../components/auth/AuthShell";
import { FormNotice, PasswordField, TextField } from "../components/auth/fields";
import Spinner from "../components/ui/Spinner";
import { ApiError, errorMessage, homePathForRole } from "../lib/api";
import { useAuth } from "../lib/auth";

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;

type FieldErrors = Partial<Record<"email" | "password", string>>;

export default function LoginPage() {
  const { signIn, pending } = useAuth();
  const navigate = useNavigate();

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  function validate(): FieldErrors {
    const next: FieldErrors = {};
    const trimmedEmail = email.trim();

    if (!trimmedEmail) {
      next.email = "Email is required.";
    } else if (!EMAIL_RE.test(trimmedEmail)) {
      next.email = "Enter a valid email address, e.g. you@company.com.";
    }

    if (!password) {
      next.password = "Password is required.";
    } else if (password.length < 8) {
      next.password = "Password must be at least 8 characters.";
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
      const user = await signIn({ email, password });
      // Success is only reported because the API confirmed it.
      navigate(homePathForRole(user.role), { replace: true });
    } catch (error) {
      if (error instanceof ApiError) {
        // Surface field-level messages from the API alongside the summary.
        const next: FieldErrors = {};
        if (error.field("email")) next.email = error.field("email");
        if (error.field("password")) next.password = error.field("password");
        if (Object.keys(next).length > 0) setErrors(next);
        setFormError(error.message);
      } else {
        setFormError(errorMessage(error));
      }
    }
  }

  return (
    <AuthShell
      title="Sign in to TalentOrbit"
      subtitle="Enter your credentials to reach your workspace."
      footer={
        <p>
          New to TalentOrbit?{" "}
          <Link to="/register" className="font-semibold text-orbit-400 hover:text-orbit-300">
            Create an account
          </Link>
        </p>
      }
    >
      <form onSubmit={handleSubmit} noValidate className="space-y-4">
        <TextField
          label="Email address"
          type="email"
          name="email"
          autoComplete="email"
          placeholder="you@company.com"
          icon={Mail}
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
          autoComplete="current-password"
          placeholder="••••••••"
          hint="Minimum 8 characters."
          value={password}
          onChange={(event) => {
            setPassword(event.target.value);
            setFormError(null);
            if (errors.password) setErrors((prev) => ({ ...prev, password: undefined }));
          }}
          error={errors.password}
        />

        {formError ? (
          <FormNotice tone="error" title="Could not sign you in">
            <p>{formError}</p>
          </FormNotice>
        ) : null}

        <button type="submit" disabled={pending} className="btn-primary w-full py-3 disabled:cursor-not-allowed disabled:opacity-60">
          {pending ? (
            <Spinner label="Signing in…" />
          ) : (
            <>
              <Lock className="h-4 w-4" aria-hidden="true" />
              Sign in
            </>
          )}
        </button>

        <Link to="/" className="btn-ghost w-full py-3">
          Back to home page
        </Link>
      </form>
    </AuthShell>
  );
}
