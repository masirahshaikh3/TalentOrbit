/**
 * Demonstration data for the dashboards.
 *
 * The Go API does not expose domain endpoints yet (they arrive in Phase 3),
 * so every dashboard renders this clearly-labelled sample dataset instead of
 * faking network requests. Swap `src/data/demo.ts` for API calls when the
 * endpoints land — the component contracts stay the same.
 */

// ---------------------------------------------------------------- types ----

export type ApplicationStage =
  | "applied"
  | "screening"
  | "interview"
  | "offer"
  | "rejected";

export interface JobApplication {
  id: string;
  company: string;
  position: string;
  location: string;
  appliedAt: string;
  stage: ApplicationStage;
  matchScore: number;
}

export interface RecommendedJob {
  id: string;
  title: string;
  company: string;
  companyInitials: string;
  location: string;
  workMode: "Remote" | "Hybrid" | "On-site";
  employmentType: string;
  salary: string;
  postedAt: string;
  matchScore: number;
  skills: string[];
  summary: string;
  requirements: string[];
}

export interface Skill {
  name: string;
  proficiency: number;
  demand: "High" | "Medium" | "Steady";
}

export interface ExperienceEntry {
  id: string;
  role: string;
  company: string;
  period: string;
  highlights: string[];
}

export interface ProfileChecklistItem {
  id: string;
  label: string;
  detail: string;
  done: boolean;
}

export interface Applicant {
  id: string;
  name: string;
  initials: string;
  position: string;
  stage: ApplicationStage;
  matchScore: number;
  appliedAt: string;
  location: string;
  topSkills: string[];
}

export interface RecruiterJob {
  id: string;
  title: string;
  location: string;
  status: "open" | "draft" | "closed";
  applicants: number;
  postedAt: string;
  owner: string;
}

export interface PipelineStage {
  id: string;
  label: string;
  count: number;
  conversion?: number;
}

export interface ActivityEvent {
  id: string;
  actor: string;
  action: string;
  target: string;
  at: string;
  kind: "application" | "stage" | "job" | "offer" | "interview" | "system";
}

// ------------------------------------------------------------- candidate ----

export const candidateProfile = {
  name: "Maya Chen",
  initials: "MC",
  headline: "Senior Frontend Engineer",
  location: "Berlin, Germany",
  email: "maya.chen@example.com",
  openToWork: true,
  profileCompletion: 78,
  memberSince: "March 2025",
};

export const candidateStats = [
  { id: "applications", label: "Applications", value: 12, delta: "+3 this week" },
  { id: "interviews", label: "Interviews", value: 3, delta: "1 scheduled Thu" },
  { id: "matches", label: "Job matches", value: 8, delta: "2 above 90%" },
] as const;

export const recentApplications: JobApplication[] = [
  {
    id: "app-1",
    company: "Stripe",
    position: "Senior Frontend Engineer",
    location: "Berlin · Hybrid",
    appliedAt: "2026-12-02",
    stage: "interview",
    matchScore: 94,
  },
  {
    id: "app-2",
    company: "Spotify",
    position: "Frontend Engineer II",
    location: "Stockholm · Remote-friendly",
    appliedAt: "2026-11-27",
    stage: "screening",
    matchScore: 91,
  },
  {
    id: "app-3",
    company: "N26",
    position: "Product Engineer, Web",
    location: "Berlin · Hybrid",
    appliedAt: "2026-11-18",
    stage: "offer",
    matchScore: 92,
  },
  {
    id: "app-4",
    company: "Zalando",
    position: "Senior React Developer",
    location: "Berlin · On-site",
    appliedAt: "2026-11-21",
    stage: "applied",
    matchScore: 88,
  },
  {
    id: "app-5",
    company: "Celonis",
    position: "UI Engineer",
    location: "Madrid · Remote",
    appliedAt: "2026-11-14",
    stage: "applied",
    matchScore: 86,
  },
  {
    id: "app-6",
    company: "Delivery Hero",
    position: "Frontend Platform Engineer",
    location: "Berlin · Hybrid",
    appliedAt: "2026-11-05",
    stage: "rejected",
    matchScore: 79,
  },
];

export const recommendedJobs: RecommendedJob[] = [
  {
    id: "job-stripe-senior-frontend",
    title: "Senior Frontend Engineer",
    company: "Stripe",
    companyInitials: "ST",
    location: "Berlin, Germany",
    workMode: "Hybrid",
    employmentType: "Full-time",
    salary: "€85k – €110k",
    postedAt: "2026-12-08",
    matchScore: 94,
    skills: ["React", "TypeScript", "Design systems", "Performance"],
    summary:
      "Own the checkout and payments UI used by millions of businesses, working closely with design and platform teams.",
    requirements: [
      "6+ years building production web applications with React and TypeScript",
      "Experience designing and maintaining a component library",
      "Strong grasp of web performance and accessibility standards",
      "Comfortable partnering with design and backend teams end to end",
    ],
  },
  {
    id: "job-spotify-frontend-ii",
    title: "Frontend Engineer II",
    company: "Spotify",
    companyInitials: "SP",
    location: "Stockholm, Sweden",
    workMode: "Remote",
    employmentType: "Full-time",
    salary: "€70k – €90k",
    postedAt: "2026-12-05",
    matchScore: 91,
    skills: ["React", "TypeScript", "Testing", "GraphQL"],
    summary:
      "Build listener-facing surfaces for a product used by hundreds of millions of people every month.",
    requirements: [
      "3+ years of professional frontend experience",
      "Solid testing habits with Jest and React Testing Library",
      "Experience consuming GraphQL or REST APIs",
      "Clear written communication in a distributed team",
    ],
  },
  {
    id: "job-n26-product-engineer",
    title: "Product Engineer, Web",
    company: "N26",
    companyInitials: "N26",
    location: "Berlin, Germany",
    workMode: "Hybrid",
    employmentType: "Full-time",
    salary: "€78k – €98k",
    postedAt: "2026-12-03",
    matchScore: 90,
    skills: ["React", "Next.js", "TypeScript", "Observability"],
    summary:
      "Ship banking experiences end to end — from product discovery to rollout and monitoring.",
    requirements: [
      "Product-minded engineer with full ownership mindset",
      "Production experience with Next.js or a similar framework",
      "Familiarity with feature flags, A/B testing and analytics",
      "Interest in fintech security and compliance basics",
    ],
  },
  {
    id: "job-celonis-ui-engineer",
    title: "UI Engineer",
    company: "Celonis",
    companyInitials: "CE",
    location: "Madrid, Spain",
    workMode: "Remote",
    employmentType: "Full-time",
    salary: "€72k – €92k",
    postedAt: "2026-11-29",
    matchScore: 86,
    skills: ["React", "CSS", "Data visualisation", "Accessibility"],
    summary:
      "Turn process-mining data into interfaces that operations teams can act on immediately.",
    requirements: [
      "Strong CSS fundamentals and an eye for visual detail",
      "Experience building charts or data-heavy interfaces",
      "Commitment to accessible, inclusive UI",
      "Willingness to work across time zones",
    ],
  },
  {
    id: "job-figma-design-engineer",
    title: "Design Engineer",
    company: "Figma",
    companyInitials: "FI",
    location: "London, United Kingdom",
    workMode: "Hybrid",
    employmentType: "Full-time",
    salary: "£80k – £100k",
    postedAt: "2026-11-26",
    matchScore: 84,
    skills: ["React", "TypeScript", "Motion", "Design systems"],
    summary:
      "Prototype and productionise the interaction details that make collaborative editing feel instant.",
    requirements: [
      "Portfolio demonstrating polished interaction work",
      "Fluency in React, TypeScript and CSS animations",
      "Comfort collaborating daily with product designers",
      "Experience shipping to a large existing codebase",
    ],
  },
];

export const skillOverview: Skill[] = [
  { name: "React", proficiency: 92, demand: "High" },
  { name: "TypeScript", proficiency: 88, demand: "High" },
  { name: "CSS & Tailwind", proficiency: 90, demand: "High" },
  { name: "Accessibility", proficiency: 84, demand: "Medium" },
  { name: "Testing (Jest, RTL)", proficiency: 76, demand: "Medium" },
  { name: "GraphQL", proficiency: 72, demand: "Steady" },
  { name: "Node.js", proficiency: 65, demand: "Medium" },
];

export const experience: ExperienceEntry[] = [
  {
    id: "exp-1",
    role: "Senior Frontend Engineer",
    company: "Kolibri Digital",
    period: "2023 – Present",
    highlights: [
      "Led migration of a 180-screen admin suite to React 19 and TypeScript",
      "Cut largest-contentful-paint by 41% across the customer portal",
      "Mentored four engineers and ran the frontend guild",
    ],
  },
  {
    id: "exp-2",
    role: "Frontend Engineer",
    company: "Betahaus Labs",
    period: "2020 – 2023",
    highlights: [
      "Built the design system adopted by five product teams",
      "Introduced component-level testing, raising coverage from 12% to 68%",
    ],
  },
  {
    id: "exp-3",
    role: "Junior Web Developer",
    company: "Freelance",
    period: "2018 – 2020",
    highlights: ["Delivered 20+ client sites with a focus on performance and SEO"],
  },
];

export const profileChecklist: ProfileChecklistItem[] = [
  {
    id: "chk-1",
    label: "Verified email address",
    detail: "maya.chen@example.com confirmed on 14 Mar 2025",
    done: true,
  },
  {
    id: "chk-2",
    label: "Work experience",
    detail: "3 positions added",
    done: true,
  },
  {
    id: "chk-3",
    label: "Skills",
    detail: "7 skills listed with proficiency levels",
    done: true,
  },
  {
    id: "chk-4",
    label: "Uploaded CV",
    detail: "maya-chen-cv.pdf · updated 21 Nov 2026",
    done: true,
  },
  {
    id: "chk-5",
    label: "Portfolio or website",
    detail: "Add a link so recruiters can see your work",
    done: false,
  },
  {
    id: "chk-6",
    label: "Job preferences",
    detail: "Set salary range, notice period and remote preference",
    done: false,
  },
];

// -------------------------------------------------------------- recruiter ----

export const recruiterProfile = {
  name: "Daniel Okafor",
  initials: "DO",
  headline: "Talent Acquisition Lead",
  company: "Heliosoft",
  email: "daniel.okafor@example.com",
  memberSince: "January 2025",
};

export const recruiterStats = [
  { id: "open-jobs", label: "Open jobs", value: 6, delta: "+1 this week" },
  { id: "candidates", label: "Candidates", value: 148, delta: "+24 this week" },
  { id: "interviews", label: "Interviews", value: 9, delta: "4 today" },
  { id: "reviews", label: "Pending reviews", value: 12, delta: "oldest 2d" },
] as const;

export const recentApplicants: Applicant[] = [
  {
    id: "apl-1",
    name: "Sofia Marino",
    initials: "SM",
    position: "Senior Backend Engineer",
    stage: "interview",
    matchScore: 95,
    appliedAt: "2026-12-11",
    location: "Milan, IT",
    topSkills: ["Go", "PostgreSQL", "Kubernetes"],
  },
  {
    id: "apl-2",
    name: "Liam Park",
    initials: "LP",
    position: "Senior Backend Engineer",
    stage: "screening",
    matchScore: 92,
    appliedAt: "2026-12-11",
    location: "Remote, KR",
    topSkills: ["Go", "gRPC", "AWS"],
  },
  {
    id: "apl-3",
    name: "Aisha Khan",
    initials: "AK",
    position: "Product Designer",
    stage: "offer",
    matchScore: 90,
    appliedAt: "2026-12-09",
    location: "London, UK",
    topSkills: ["Figma", "Design systems", "Research"],
  },
  {
    id: "apl-4",
    name: "Tomás Rivera",
    initials: "TR",
    position: "Frontend Engineer",
    stage: "applied",
    matchScore: 87,
    appliedAt: "2026-12-10",
    location: "Madrid, ES",
    topSkills: ["React", "TypeScript", "Testing"],
  },
  {
    id: "apl-5",
    name: "Noah Fischer",
    initials: "NF",
    position: "Frontend Engineer",
    stage: "screening",
    matchScore: 84,
    appliedAt: "2026-12-08",
    location: "Berlin, DE",
    topSkills: ["Vue", "TypeScript", "CSS"],
  },
  {
    id: "apl-6",
    name: "Priya Raman",
    initials: "PR",
    position: "Data Analyst",
    stage: "rejected",
    matchScore: 61,
    appliedAt: "2026-12-06",
    location: "Bengaluru, IN",
    topSkills: ["SQL", "Python", "Tableau"],
  },
];

export const pipelineStages: PipelineStage[] = [
  { id: "sourced", label: "Sourced", count: 64 },
  { id: "applied", label: "Applied", count: 42, conversion: 66 },
  { id: "screening", label: "Screening", count: 18, conversion: 43 },
  { id: "interview", label: "Interview", count: 14, conversion: 78 },
  { id: "offer", label: "Offer", count: 5, conversion: 36 },
  { id: "hired", label: "Hired", count: 3, conversion: 60 },
];

export const recentActivity: ActivityEvent[] = [
  {
    id: "act-1",
    actor: "Sofia Marino",
    action: "moved to",
    target: "Interview · Senior Backend Engineer",
    at: "2026-12-12T08:40:00Z",
    kind: "stage",
  },
  {
    id: "act-2",
    actor: "Liam Park",
    action: "applied to",
    target: "Senior Backend Engineer",
    at: "2026-12-12T07:15:00Z",
    kind: "application",
  },
  {
    id: "act-3",
    actor: "Daniel Okafor",
    action: "published",
    target: "Product Designer (Berlin · Hybrid)",
    at: "2026-12-11T16:05:00Z",
    kind: "job",
  },
  {
    id: "act-4",
    actor: "Aisha Khan",
    action: "received an offer for",
    target: "Product Designer",
    at: "2026-12-11T11:30:00Z",
    kind: "offer",
  },
  {
    id: "act-5",
    actor: "Tomás Rivera",
    action: "interview scheduled for",
    target: "Frontend Engineer · 15 Dec, 14:00",
    at: "2026-12-10T18:20:00Z",
    kind: "interview",
  },
  {
    id: "act-6",
    actor: "System",
    action: "parsed CV and extracted 9 skills from",
    target: "Noah Fischer",
    at: "2026-12-10T09:02:00Z",
    kind: "system",
  },
];

export const recruiterJobs: RecruiterJob[] = [
  {
    id: "rj-1",
    title: "Senior Backend Engineer",
    location: "Berlin · Hybrid",
    status: "open",
    applicants: 38,
    postedAt: "2026-11-24",
    owner: "Daniel Okafor",
  },
  {
    id: "rj-2",
    title: "Frontend Engineer",
    location: "Berlin · Hybrid",
    status: "open",
    applicants: 52,
    postedAt: "2026-12-01",
    owner: "Marta Nowak",
  },
  {
    id: "rj-3",
    title: "Product Designer",
    location: "Berlin · Hybrid",
    status: "open",
    applicants: 27,
    postedAt: "2026-12-11",
    owner: "Daniel Okafor",
  },
  {
    id: "rj-4",
    title: "Data Analyst",
    location: "Remote · EU",
    status: "open",
    applicants: 19,
    postedAt: "2026-11-18",
    owner: "Marta Nowak",
  },
  {
    id: "rj-5",
    title: "Engineering Manager, Platform",
    location: "Munich · On-site",
    status: "draft",
    applicants: 0,
    postedAt: "2026-12-09",
    owner: "Daniel Okafor",
  },
  {
    id: "rj-6",
    title: "Technical Support Specialist",
    location: "Kraków · Hybrid",
    status: "closed",
    applicants: 64,
    postedAt: "2026-10-14",
    owner: "Marta Nowak",
  },
];

export const candidatePool: Applicant[] = [
  ...recentApplicants,
  {
    id: "apl-7",
    name: "Elena Petrova",
    initials: "EP",
    position: "Senior Backend Engineer",
    stage: "applied",
    matchScore: 89,
    appliedAt: "2026-12-07",
    location: "Sofia, BG",
    topSkills: ["Go", "Redis", "Terraform"],
  },
  {
    id: "apl-8",
    name: "Jonas Weber",
    initials: "JW",
    position: "Engineering Manager, Platform",
    stage: "screening",
    matchScore: 83,
    appliedAt: "2026-12-05",
    location: "Munich, DE",
    topSkills: ["Leadership", "Go", "AWS"],
  },
  {
    id: "apl-9",
    name: "Mei Tanaka",
    initials: "MT",
    position: "Product Designer",
    stage: "interview",
    matchScore: 91,
    appliedAt: "2026-12-04",
    location: "Remote, JP",
    topSkills: ["Figma", "Prototyping", "Accessibility"],
  },
];
