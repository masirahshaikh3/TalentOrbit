/* Real-browser end-to-end check for Phase 3.
 *
 * Seeds the API over HTTP (recruiter + candidate, profile, skill, CV, job),
 * then drives headless Chrome through the actual UI: login, job board, apply,
 * applications, profile, talent pool, pipeline and a job-status mutation.
 *
 * Usage — API on :8080, Vite dev server on :5173, Chrome installed:
 *   node scripts/e2e_browser.mjs
 */
import { execFile, spawn } from "node:child_process";
import { readFile } from "node:fs/promises";

const API = "http://localhost:8080";
const WEB = "http://localhost:5173";
const CHROME = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome";
const DEBUG_PORT = 9333;
const ORIGIN = "http://localhost:5173";
const STAMP = Date.now();
const DOCX = "/tmp/e2e_resume.docx";

let passed = 0;
let failed = 0;
function check(label, ok, detail = "") {
  if (ok) {
    passed += 1;
    console.log(`OK   ${label}`);
  } else {
    failed += 1;
    console.log(`FAIL ${label}${detail ? ` — ${detail}` : ""}`);
  }
}

// --------------------------------------------------------------- API seed --

class Jar {
  constructor() {
    this.cookies = new Map();
  }
  header() {
    return [...this.cookies.entries()].map(([k, v]) => `${k}=${v}`).join("; ");
  }
  absorb(response) {
    const raw = typeof response.headers.getSetCookie === "function"
      ? response.headers.getSetCookie()
      : [];
    for (const line of raw) {
      const [pair] = line.split(";");
      const idx = pair.indexOf("=");
      if (idx > 0) this.cookies.set(pair.slice(0, idx).trim(), pair.slice(idx + 1).trim());
    }
  }
}

async function api(method, path, body, jar, extra = {}) {
  const headers = { Origin: ORIGIN, ...extra };
  if (jar && jar.cookies.size > 0) headers.Cookie = jar.header();
  let payload;
  if (body instanceof FormData) {
    payload = body;
  } else if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    payload = JSON.stringify(body);
  }
  const response = await fetch(`${API}${path}`, {
    method,
    headers,
    body: payload,
    redirect: "manual",
  });
  if (jar) jar.absorb(response);
  const text = await response.text();
  let json = null;
  try {
    json = text ? JSON.parse(text) : null;
  } catch {
    /* non-JSON body */
  }
  return { status: response.status, json, text };
}

// ------------------------------------------------------------------- CDP ----

class CDP {
  constructor(ws) {
    this.ws = ws;
    this.id = 0;
    this.pending = new Map();
    this.handlers = [];
    ws.addEventListener("message", (event) => {
      const msg = JSON.parse(event.data);
      if (msg.id && this.pending.has(msg.id)) {
        const { resolve, reject } = this.pending.get(msg.id);
        this.pending.delete(msg.id);
        if (msg.error) reject(new Error(msg.error.message));
        else resolve(msg.result);
      } else if (msg.method) {
        for (const handler of this.handlers) handler(msg);
      }
    });
  }
  send(method, params = {}) {
    const id = ++this.id;
    this.ws.send(JSON.stringify({ id, method, params }));
    return new Promise((resolve, reject) => this.pending.set(id, { resolve, reject }));
  }
  on(handler) {
    this.handlers.push(handler);
  }
  async evaluate(expression) {
    const result = await this.send("Runtime.evaluate", {
      expression,
      awaitPromise: true,
      returnByValue: true,
    });
    if (result.exceptionDetails) {
      throw new Error(
        result.exceptionDetails.exception?.description ||
          result.exceptionDetails.exception?.value ||
          result.exceptionDetails.text ||
          "evaluation failed",
      );
    }
    return result.result?.value;
  }
  async waitFor(expression, timeoutMs = 15000, label = expression) {
    const deadline = Date.now() + timeoutMs;
    let last;
    while (Date.now() < deadline) {
      try {
        last = await this.evaluate(expression);
        if (last) return last;
      } catch (error) {
        last = error.message;
      }
      await new Promise((resolve) => setTimeout(resolve, 150));
    }
    throw new Error(`timeout waiting for ${label} (last: ${JSON.stringify(last)})`);
  }
  async goto(url) {
    await this.send("Page.navigate", { url });
    await this.waitFor("document.readyState === 'complete'", 15000, "page load");
  }
}

// In-page helpers injected into every evaluation.
const HELPERS = `
  window.__fill = (selector, value) => {
    const el = document.querySelector(selector);
    if (!el) return false;
    const proto = el.tagName === "TEXTAREA" ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
    Object.getOwnPropertyDescriptor(proto, "value").set.call(el, value);
    el.dispatchEvent(new Event("input", { bubbles: true }));
    return true;
  };
  window.__clickText = (selector, text) => {
    const el = [...document.querySelectorAll(selector)].find(
      (node) => node.textContent.trim().includes(text),
    );
    if (!el) return false;
    el.click();
    return true;
  };
  window.__text = () => document.body.innerText;
  true;
`;

async function login(cdp, email, password) {
  await cdp.goto(`${WEB}/login`);
  await cdp.waitFor('!!document.querySelector(\'input[name="email"]\')', 15000, "login form");
  await cdp.evaluate(`${HELPERS}
    __fill('input[name="email"]', ${JSON.stringify(email)});
    __fill('input[name="password"]', ${JSON.stringify(password)});
    document.querySelector("form button[type=submit]").click();
    true;`);
}

async function main() {
  // ---- seed -------------------------------------------------------------
  const recruiterJar = new Jar();
  const candidateJar = new Jar();

  const recruiterEmail = `margaret+${STAMP}@example.com`;
  const candidateEmail = `alan+${STAMP}@example.com`;
  const password = "correct horse 9";

  const recReg = await api("POST", "/api/v1/auth/register", {
    full_name: "Margaret Hamilton",
    email: recruiterEmail,
    password,
    confirm_password: password,
    role: "recruiter",
  }, recruiterJar);
  check("seed: recruiter registered", recReg.status === 201, `got ${recReg.status}`);

  const candReg = await api("POST", "/api/v1/auth/register", {
    full_name: "Alan Turing",
    email: candidateEmail,
    password,
    confirm_password: password,
    role: "candidate",
  }, candidateJar);
  check("seed: candidate registered", candReg.status === 201, `got ${candReg.status}`);

  const profile = await api("PUT", "/api/v1/candidate/profile", {
    headline: "Compiler engineer",
    summary: "I build language tooling and static analysers.",
    location: "Manchester, UK",
    portfolio_url: "",
    open_to_work: true,
    desired_roles: ["Backend Engineer"],
    work_mode: "Remote",
    notice_period: "1 month",
    salary_min: 70000,
    salary_max: 90000,
    salary_currency: "gbp",
  }, candidateJar);
  check("seed: profile saved", profile.status === 200, `got ${profile.status}`);

  const skill = await api("POST", "/api/v1/candidate/skills", { name: "Go", proficiency: 85 }, candidateJar);
  check("seed: skill added", skill.status === 201, `got ${skill.status}`);

  // A minimal but genuinely valid .docx for the upload assertions.
  try {
    await readFile(DOCX);
  } catch {
    await new Promise((resolve, reject) => {
      execFile("python3", [new URL("./make_docx.py", import.meta.url).pathname, DOCX], (error) =>
        error ? reject(error) : resolve(),
      );
    });
  }
  const docx = await readFile(DOCX);
  const form = new FormData();
  form.append("file", new Blob([docx], {
    type: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
  }), "e2e_resume.docx");
  const cv = await api("POST", "/api/v1/candidate/cvs", form, candidateJar);
  check("seed: CV uploaded", cv.status === 201, `got ${cv.status} ${cv.text.slice(0, 160)}`);

  const job = await api("POST", "/api/v1/recruiter/jobs", {
    company: "Bletchley Systems",
    title: "Compilers Engineer",
    description: "Build and maintain the static analysis toolchain used across the platform.",
    requirements: ["Strong CS fundamentals", "Experience with parsers"],
    location: "Manchester",
    work_mode: "Hybrid",
    employment_type: "Full-time",
    experience_level: "Senior",
    salary_min: 80000,
    salary_max: 110000,
    salary_currency: "GBP",
    skills: ["Go", "PostgreSQL"],
  }, recruiterJar);
  check("seed: job created", job.status === 201, `got ${job.status} ${job.text.slice(0, 160)}`);
  const jobID = job.json?.job?.id;

  const published = await api("POST", `/api/v1/recruiter/jobs/${jobID}/publish`, {}, recruiterJar);
  check("seed: job published", published.status === 200, `got ${published.status}`);

  // ---- browser ----------------------------------------------------------
  const chrome = spawn(CHROME, [
    "--headless=new",
    `--remote-debugging-port=${DEBUG_PORT}`,
    "--remote-allow-Origins=*",
    "--user-data-dir=/tmp/to-chrome-profile-" + STAMP,
    "--no-first-run",
    "--no-default-browser-check",
    "--window-size=1400,1000",
    "about:blank",
  ], { stdio: "ignore" });

  let cdp;
  try {
    let target = null;
    for (let i = 0; i < 60 && !target; i++) {
      try {
        const response = await fetch(`http://127.0.0.1:${DEBUG_PORT}/json/new?${encodeURIComponent(`${WEB}/login`)}`, { method: "PUT" });
        if (response.ok) target = await response.json();
      } catch {
        /* chrome not up yet */
      }
      if (!target) await new Promise((resolve) => setTimeout(resolve, 250));
    }
    if (!target) throw new Error("could not open a Chrome target");

    const ws = new WebSocket(target.webSocketDebuggerUrl);
    await new Promise((resolve, reject) => {
      ws.addEventListener("open", resolve, { once: true });
      ws.addEventListener("error", reject, { once: true });
    });
    cdp = new CDP(ws);
    await cdp.send("Page.enable");
    await cdp.send("Runtime.enable");
    await cdp.send("Network.enable");

    // ------------------------------------------------ recruiter signs in --
    await login(cdp, recruiterEmail, password);
    await cdp.waitFor(
      "location.pathname === '/recruiter' && document.body.innerText.includes('Good morning, Margaret')",
      20000,
      "recruiter dashboard greeting",
    );
    check("recruiter: signed in and greeted by name", true);

    await cdp.goto(`${WEB}/recruiter/jobs`);
    await cdp.waitFor(
      `document.body.innerText.includes("Compilers Engineer")`,
      20000,
      "job listing row",
    );
    check("recruiter: listing appears with its title", true);

    // ------------------------------------------------ candidate signs in --
    await cdp.send("Network.clearBrowserCookies");
    await login(cdp, candidateEmail, password);
    await cdp.waitFor(
      "location.pathname === '/candidate' && document.body.innerText.includes('Good morning, Alan')",
      20000,
      "candidate dashboard greeting",
    );
    check("candidate: signed in and greeted by name", true);

    await cdp.goto(`${WEB}/candidate/jobs`);
    await cdp.waitFor(
      `document.body.innerText.includes("Compilers Engineer")`,
      20000,
      "job board card",
    );
    check("candidate: sees the published job on the board", true);

    await cdp.evaluate(`${HELPERS}
      __clickText('a[href="/candidate/jobs/${jobID}"]', 'Compilers Engineer');
      true;`);
    await cdp.waitFor(
      `location.pathname === '/candidate/jobs/${jobID}' && !!document.querySelector('#apply-cover-note')`,
      20000,
      "job detail apply form",
    );
    check("candidate: job detail renders the apply form", true);

    await cdp.evaluate(`${HELPERS}
      __fill('#apply-cover-note', 'I have worked on Go compilers for four years.');
      document.querySelector('form button[type=submit]').click();
      true;`);
    await cdp.waitFor(
      "document.body.innerText.includes('You have applied to this role')",
      20000,
      "application confirmation",
    );
    check("candidate: application submitted (backend confirmed)", true);

    await cdp.goto(`${WEB}/candidate/applications`);
    await cdp.waitFor(
      `document.body.innerText.includes("Compilers Engineer") && document.body.innerText.includes("Applied")`,
      20000,
      "applications table row",
    );
    check("candidate: application listed with stage Applied", true);

    await cdp.goto(`${WEB}/candidate/profile`);
    await cdp.waitFor(
      `document.body.innerText.includes("e2e_resume.docx") && document.body.innerText.includes("Go")`,
      20000,
      "profile CV and skills",
    );
    check("candidate: profile shows the uploaded CV and skills", true);

    // ------------------------------------------------ recruiter reviews ---
    await cdp.send("Network.clearBrowserCookies");
    await login(cdp, recruiterEmail, password);
    await cdp.waitFor(
      "location.pathname === '/recruiter' && document.body.innerText.includes('Good morning, Margaret')",
      20000,
      "recruiter dashboard reload",
    );

    await cdp.goto(`${WEB}/recruiter/candidates`);
    await cdp.waitFor(
      `document.body.innerText.includes("Alan Turing")`,
      20000,
      "talent pool card",
    );
    check("recruiter: candidate visible in the talent pool", true);

    await cdp.goto(`${WEB}/recruiter/pipeline`);
    await cdp.waitFor(
      `document.body.innerText.includes("in pipeline") && document.body.innerText.includes("Alan Turing")`,
      20000,
      "pipeline funnel",
    );
    check("recruiter: pipeline shows the application", true);

    await cdp.goto(`${WEB}/recruiter/jobs`);
    await cdp.waitFor(
      `document.body.innerText.includes("Compilers Engineer")`,
      20000,
      "jobs table reload",
    );
    await cdp.evaluate(`${HELPERS}
      __clickText('button', 'Close');
      true;`);
    await cdp.waitFor(
      "document.body.innerText.includes('Closed')",
      20000,
      "listing closed",
    );
    check("recruiter: closed the listing through the UI", true);

    const board = await api("GET", "/api/v1/candidate/jobs", undefined, null);
    const stillThere = (board.json?.jobs ?? []).some((entry) => entry.id === jobID);
    check("closed listing disappears from the board", !stillThere);
  } catch (error) {
    failed += 1;
    console.error(`FAIL browser run: ${error.message}`);
  } finally {
    try {
      if (cdp) cdp.ws.close();
    } catch {
      /* ignore */
    }
    chrome.kill();
  }

  console.log(`\npassed: ${passed}, failed: ${failed}`);
  process.exit(failed === 0 ? 0 : 1);
}

await main();
