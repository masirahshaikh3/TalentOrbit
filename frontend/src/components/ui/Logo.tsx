import { Link } from "react-router-dom";

interface LogoProps {
  size?: "sm" | "md" | "lg";
  to?: string;
}

const sizes = {
  sm: "h-8 w-8 rounded-lg",
  md: "h-10 w-10 rounded-xl",
  lg: "h-12 w-12 rounded-xl",
};

/** Orbit mark: violet core with a tilted ring and satellite dot. */
function Mark({ className }: { className: string }) {
  return (
    <span className={`relative inline-flex items-center justify-center bg-gradient-to-br from-orbit-600 to-orbit-700 ring-1 ring-orbit-400/40 ${className}`}>
      <svg viewBox="0 0 32 32" fill="none" aria-hidden="true" className="h-3/5 w-3/5">
        <circle cx="16" cy="16" r="5" fill="white" fillOpacity="0.95" />
        <ellipse
          cx="16"
          cy="16"
          rx="13"
          ry="6"
          stroke="white"
          strokeOpacity="0.75"
          strokeWidth="1.6"
          transform="rotate(-30 16 16)"
        />
        <circle cx="26" cy="9.5" r="2.2" fill="#38BDF8" />
      </svg>
    </span>
  );
}

export default function Logo({ size = "md", to = "/" }: LogoProps) {
  const mark = <Mark className={sizes[size]} />;
  const text = (
    <span className="text-lg font-bold tracking-tight text-slate-50">
      Talent<span className="text-orbit-400">Orbit</span>
    </span>
  );

  return (
    <Link to={to} className="flex items-center gap-2.5" aria-label="TalentOrbit home">
      {mark}
      {text}
    </Link>
  );
}
