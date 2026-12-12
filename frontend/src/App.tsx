import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import { useEffect } from "react";
import LandingPage from "./pages/LandingPage";
import LoginPage from "./pages/LoginPage";
import RegisterPage from "./pages/RegisterPage";
import NotFoundPage from "./pages/NotFoundPage";
import DashboardShell from "./components/dashboard/DashboardShell";
import CandidateDashboard from "./pages/candidate/CandidateDashboard";
import ApplicationsPage from "./pages/candidate/ApplicationsPage";
import JobsPage from "./pages/candidate/JobsPage";
import JobDetailPage from "./pages/candidate/JobDetailPage";
import ProfilePage from "./pages/candidate/ProfilePage";
import RecruiterDashboard from "./pages/recruiter/RecruiterDashboard";
import RecruiterJobsPage from "./pages/recruiter/RecruiterJobsPage";
import CandidatesPage from "./pages/recruiter/CandidatesPage";
import PipelinePage from "./pages/recruiter/PipelinePage";
import { AuthProvider, RedirectIfAuthenticated, RequireAuth } from "./lib/auth";

/** Scroll to the top whenever the route changes. */
function ScrollToTop() {
  const { pathname } = useLocation();
  useEffect(() => {
    window.scrollTo({ top: 0, behavior: "instant" });
  }, [pathname]);
  return null;
}

export function AppRoutes() {
  return (
    <>
      <ScrollToTop />
      <Routes>
        <Route path="/" element={<LandingPage />} />

        {/* Only anonymous visitors may open the auth screens. */}
        <Route
          path="/login"
          element={
            <RedirectIfAuthenticated>
              <LoginPage />
            </RedirectIfAuthenticated>
          }
        />
        <Route
          path="/register"
          element={
            <RedirectIfAuthenticated>
              <RegisterPage />
            </RedirectIfAuthenticated>
          }
        />

        {/* Each workspace requires a signed-in account of that role. */}
        <Route
          path="/candidate"
          element={
            <RequireAuth role="candidate">
              <DashboardShell role="candidate" />
            </RequireAuth>
          }
        >
          <Route index element={<CandidateDashboard />} />
          <Route path="applications" element={<ApplicationsPage />} />
          <Route path="jobs" element={<JobsPage />} />
          <Route path="jobs/:jobId" element={<JobDetailPage />} />
          <Route path="profile" element={<ProfilePage />} />
        </Route>

        <Route
          path="/recruiter"
          element={
            <RequireAuth role="recruiter">
              <DashboardShell role="recruiter" />
            </RequireAuth>
          }
        >
          <Route index element={<RecruiterDashboard />} />
          <Route path="jobs" element={<RecruiterJobsPage />} />
          <Route path="candidates" element={<CandidatesPage />} />
          <Route path="pipeline" element={<PipelinePage />} />
        </Route>

        <Route path="/dashboard" element={<Navigate to="/candidate" replace />} />
        <Route path="*" element={<NotFoundPage />} />
      </Routes>
    </>
  );
}

export default function App() {
  return (
    <AuthProvider>
      <AppRoutes />
    </AuthProvider>
  );
}
