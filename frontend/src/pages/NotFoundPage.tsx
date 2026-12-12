import { Link, useLocation } from "react-router-dom";
import { Compass, Home } from "lucide-react";
import Logo from "../components/ui/Logo";

export default function NotFoundPage() {
  const { pathname } = useLocation();

  return (
    <div className="flex min-h-screen flex-col items-center justify-center px-4 text-center">
      <Logo />
      <p className="mt-10 bg-gradient-to-r from-orbit-400 to-halo-400 bg-clip-text text-7xl font-bold text-transparent">
        404
      </p>
      <h1 className="mt-3 text-xl font-semibold">That page is not in orbit</h1>
      <p className="mt-2 max-w-md text-sm text-slate-400">
        No route matches <code className="rounded bg-white/6 px-1.5 py-0.5 text-slate-300">{pathname}</code>.
        It may have moved, or it might arrive in a later phase.
      </p>
      <div className="mt-7 flex flex-wrap justify-center gap-3">
        <Link to="/" className="btn-primary">
          <Home className="h-4 w-4" aria-hidden="true" />
          Back to home
        </Link>
        <Link to="/candidate" className="btn-ghost">
          <Compass className="h-4 w-4" aria-hidden="true" />
          Open a workspace
        </Link>
      </div>
    </div>
  );
}
