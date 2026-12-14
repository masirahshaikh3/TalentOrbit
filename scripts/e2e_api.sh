#!/usr/bin/env bash
# Live end-to-end check of the Phase 3 API against a real PostgreSQL.
#
# Usage (the API must already be running and migrated):
#   ./scripts/e2e_api.sh
#
# For repeatable runs, truncate the domain tables first — several assertions
# count what is on the job board:
#   psql "$DATABASE_URL" -c "TRUNCATE users, sessions, jobs, applications,
#     cvs, skills, candidate_skills, job_skills, profile_experience,
#     profile_education, candidate_profiles, application_events CASCADE;"
set -u

HERE="$(cd "$(dirname "$0")" && pwd)"

API="http://localhost:8080"
ORIGIN="http://localhost:5173"
STAMP=$(date +%s)
CAND=/tmp/e2e_cand.txt
REC=/tmp/e2e_rec.txt
REC2=/tmp/e2e_rec2.txt
BODY=/tmp/e2e_body.json
rm -f "$CAND" "$REC" "$REC2"

pass=0
fail=0

check() { # label expected actual
  if [ "$2" = "$3" ]; then
    pass=$((pass + 1))
    echo "OK   $1 -> $3"
  else
    fail=$((fail + 1))
    echo "FAIL $1: expected $2, got $3"
    echo "     body: $(head -c 400 "$BODY")"
  fi
}

req() { # method path cookies [json] [extra curl args...]
  local method=$1 path=$2 cookies=$3 json=""
  if [ $# -ge 4 ]; then
    json=$4
    shift 4
  else
    shift 3
  fi
  local args=(-s -o "$BODY" -w "%{http_code}" -X "$method" "$API$path" -H "Origin: $ORIGIN")
  if [ -n "$cookies" ]; then args+=(-b "$cookies" -c "$cookies"); fi
  if [ -n "$json" ]; then args+=(-H "Content-Type: application/json" -d "$json"); fi
  args+=("$@")
  curl "${args[@]}"
}

jqv() { jq -r "$1" "$BODY" 2>/dev/null; }

echo "== auth =="
code=$(req POST /api/v1/auth/register "$CAND" "{\"full_name\":\"Ada Lovelace\",\"email\":\"ada+$STAMP@example.com\",\"password\":\"correct horse 9\",\"confirm_password\":\"correct horse 9\",\"role\":\"candidate\"}")
check "register candidate" 201 "$code"
code=$(req POST /api/v1/auth/register "$REC" "{\"full_name\":\"Grace Hopper\",\"email\":\"grace+$STAMP@example.com\",\"password\":\"correct horse 9\",\"confirm_password\":\"correct horse 9\",\"role\":\"recruiter\"}")
check "register recruiter" 201 "$code"
code=$(req POST /api/v1/auth/register "$REC2" "{\"full_name\":\"Katherine J\",\"email\":\"kj+$STAMP@example.com\",\"password\":\"correct horse 9\",\"confirm_password\":\"correct horse 9\",\"role\":\"recruiter\"}")
check "register second recruiter" 201 "$code"

echo "== profile =="
code=$(req GET /api/v1/candidate/profile "$CAND")
check "empty profile" 200 "$code"
check "completion starts at 0" "0" "$(jqv '.completion.percent')"

code=$(req PUT /api/v1/candidate/profile "$CAND" '{"headline":"Senior Backend Engineer","summary":"I build reliable Go services, APIs and event pipelines for high throughput systems.","location":"Lisbon, Portugal","portfolio_url":"https://ada.dev","open_to_work":true,"desired_roles":["Backend Engineer","Platform Engineer"],"work_mode":"Remote","notice_period":"4 weeks","salary_min":70000,"salary_max":95000,"salary_currency":"eur"}')
check "update profile" 200 "$code"
# The PUT answers with the profile row; completion comes from a fresh GET.
req GET /api/v1/candidate/profile "$CAND" >/dev/null
percent=$(jqv '.completion.percent')
if [ "$percent" -gt 0 ] 2>/dev/null; then
  pass=$((pass + 1)); echo "OK   completion rose to $percent"
else
  fail=$((fail + 1)); echo "FAIL completion did not rise: $percent"
fi
check "currency normalised" "EUR" "$(jqv '.profile.salary_currency')"

code=$(req POST /api/v1/candidate/profile/experience "$CAND" '{"role":"Backend Engineer","company":"Acme","location":"Lisbon","start_date":"2020-03-01","end_date":"","is_current":true,"highlights":["Cut p95 latency by 40%"]}')
check "create experience" 201 "$code"
code=$(req POST /api/v1/candidate/profile/education "$CAND" '{"institution":"University of Lisbon","degree":"MSc","field_of_study":"Computer Science","start_date":"2016-09-01","end_date":"2018-07-01","description":"Distributed systems"}')
check "create education" 201 "$code"

code=$(req POST /api/v1/candidate/skills "$CAND" '{"name":"Go","proficiency":87}')
check "add skill" 201 "$code"
check "proficiency rounded" "85" "$(jqv '.skill.proficiency')"
code=$(req POST /api/v1/candidate/skills "$CAND" '{"name":"Go"}')
check "re-adding a skill is idempotent" 201 "$code"
code=$(req POST /api/v1/candidate/skills "$CAND" '{"name":"   "}')
check "blank skill rejected" 400 "$code"

echo "== CV upload =="
python3 "$HERE/make_docx.py" /tmp/e2e_resume.docx >/dev/null
code=$(req POST /api/v1/candidate/cvs "$CAND" "" -F "file=@/tmp/e2e_resume.docx")
check "upload docx" 201 "$code"
check "extraction complete" "complete" "$(jqv '.cv.extraction_status')"
skills_json=$(jqv '.extracted_skills | length')
if [ "$skills_json" -gt 0 ] 2>/dev/null; then
  pass=$((pass + 1)); echo "OK   extracted $skills_json skills: $(jqv '.extracted_skills | join(", ")')"
else
  fail=$((fail + 1)); echo "FAIL no skills extracted"
fi
CV_ID=$(jqv '.cv.id')

code=$(req POST /api/v1/candidate/cvs "$CAND" "" -F "file=@/tmp/e2e_resume.docx")
check "duplicate upload rejected" 409 "$code"
check "duplicate code" "duplicate_file" "$(jqv '.error.code')"

code=$(req POST /api/v1/candidate/cvs "$CAND" "" -F "file=@$HERE/make_docx.py")
check "wrong file type rejected" 415 "$code"
printf 'not a document' > /tmp/e2e_notes.txt
code=$(req POST /api/v1/candidate/cvs "$CAND" "" -F "file=@/tmp/e2e_notes.txt")
check "plain text rejected" 415 "$code"

code=$(req GET /api/v1/candidate/cvs "$CAND")
check "list CVs" 200 "$code"
code=$(curl -s -o /tmp/e2e_download.docx -D /tmp/e2e_headers.txt -w "%{http_code}" \
  -b "$CAND" "$API/api/v1/candidate/cvs/$CV_ID/download")
check "download CV" 200 "$code"
if grep -qi "attachment" /tmp/e2e_headers.txt; then
  pass=$((pass + 1)); echo "OK   download is an attachment"
else
  fail=$((fail + 1)); echo "FAIL download headers: $(cat /tmp/e2e_headers.txt)"
fi
code=$(req GET /api/v1/candidate/cvs/999999/download "$CAND")
check "missing CV download" 404 "$code"

echo "== recruiter jobs =="
JOB_JSON='{"company":"Acme Corp","title":"Backend Engineer","description":"Build and maintain reliable Go services with the team.","requirements":["5+ years experience","Strong communication"],"location":"Lisbon","work_mode":"Hybrid","employment_type":"Full-time","experience_level":"Senior","salary_min":80000,"salary_max":110000,"salary_currency":"EUR","skills":["Go","PostgreSQL","Kubernetes"]}'
code=$(req POST /api/v1/recruiter/jobs "$REC" "$JOB_JSON")
check "create job" 201 "$code"
JOB_ID=$(jqv '.job.id')
check "new job is a draft" "draft" "$(jqv '.job.status')"

code=$(req GET /api/v1/candidate/jobs "$CAND")
check "draft listing hidden from board" "0" "$(jqv '.total')"

code=$(req POST "/api/v1/recruiter/jobs/$JOB_ID/publish" "$REC" '{}')
check "publish job" 200 "$code"
check "published" "open" "$(jqv '.job.status')"

code=$(req GET "/api/v1/candidate/jobs?query=backend" "$CAND")
check "keyword search finds it" "1" "$(jqv '.total')"
code=$(req GET "/api/v1/candidate/jobs?location=berlin" "$CAND")
check "location filter excludes" "0" "$(jqv '.total')"
code=$(req GET "/api/v1/candidate/jobs?skills=Go" "$CAND")
check "skills filter finds it" "1" "$(jqv '.total')"
code=$(req GET "/api/v1/candidate/jobs?employment_type=Contract" "$CAND")
check "employment filter excludes" "0" "$(jqv '.total')"
code=$(req GET "/api/v1/candidate/jobs?work_mode=Flying" "$CAND")
check "invalid filter rejected" 400 "$code"

code=$(req GET "/api/v1/candidate/jobs/$JOB_ID" "$CAND")
check "job detail" 200 "$code"
match=$(jqv '.job.match_score')
if [ "$match" = "null" ] || [ -z "$match" ]; then
  fail=$((fail + 1)); echo "FAIL match_score missing: $match"
else
  pass=$((pass + 1)); echo "OK   match_score = $match"
fi
check "has_applied false" "false" "$(jqv '.job.has_applied')"
check "detail carries skills" "3" "$(jqv '.job.skills | length')"

BAD_JOB='{"company":"","title":"","description":"","location":"","work_mode":"Telepathic","employment_type":"Full-time","experience_level":"Wizard","requirements":[],"skills":[]}'
code=$(req POST /api/v1/recruiter/jobs "$REC" "$BAD_JOB")
check "invalid job rejected" 400 "$code"
check "field errors present" "true" "$(jqv '.error.details.fields.title != null')"

echo "== applications =="
code=$(req POST "/api/v1/candidate/jobs/$JOB_ID/apply" "$CAND" "{\"cv_id\":$CV_ID,\"cover_note\":\"I would love to work on your payments team.\"}")
check "apply" 201 "$code"
APP_ID=$(jqv '.application.id')
check "stage is applied" "applied" "$(jqv '.application.status')"
check "cv attached" "e2e_resume.docx" "$(jqv '.application.cv_name')"

code=$(req POST "/api/v1/candidate/jobs/$JOB_ID/apply" "$CAND" "{\"cv_id\":$CV_ID,\"cover_note\":\"again\"}")
check "duplicate apply rejected" 409 "$code"
check "duplicate code" "already_applied" "$(jqv '.error.code')"

code=$(req GET /api/v1/candidate/applications "$CAND")
check "my applications" "1" "$(jqv '.applications | length')"
code=$(req GET "/api/v1/candidate/jobs/$JOB_ID" "$CAND")
check "has_applied true" "true" "$(jqv '.job.has_applied')"

code=$(req GET "/api/v1/recruiter/jobs/$JOB_ID/applications" "$REC")
check "recruiter sees applications" "1" "$(jqv '.applications | length')"
check "candidate skills attached" "true" "$(jqv '.applications[0].skills | length > 0')"

code=$(req PATCH "/api/v1/recruiter/applications/$APP_ID" "$REC" '{"status":"interview"}')
check "move to interview" 200 "$code"
check "status updated" "interview" "$(jqv '.application.status')"
code=$(req PATCH "/api/v1/recruiter/applications/$APP_ID" "$REC" '{"status":"nonsense"}')
check "invalid stage rejected" 400 "$code"

code=$(req GET /api/v1/recruiter/pipeline "$REC")
check "pipeline total" "1" "$(jqv '.total')"
code=$(req GET /api/v1/recruiter/candidates "$REC")
check "talent pool" "1" "$(jqv '.candidates | length')"
code=$(req GET /api/v1/recruiter/dashboard "$REC")
check "recruiter open jobs" "1" "$(jqv '.counts.open_jobs')"
check "recruiter applicants" "1" "$(jqv '.counts.total_applicants')"
code=$(req GET /api/v1/candidate/dashboard "$CAND")
check "candidate applications" "1" "$(jqv '.counts.applications')"
check "candidate recommended" "1" "$(jqv '.recommended_jobs | length')"

echo "== ownership and roles =="
code=$(req GET "/api/v1/recruiter/jobs/$JOB_ID/applications" "$REC2")
check "foreign job applications" 404 "$code"
code=$(req PUT "/api/v1/recruiter/jobs/$JOB_ID" "$REC2" "$JOB_JSON")
check "foreign job update" 404 "$code"
code=$(req PATCH "/api/v1/recruiter/applications/$APP_ID" "$REC2" '{"status":"rejected"}')
check "foreign status update" 404 "$code"
code=$(req GET /api/v1/recruiter/jobs "$CAND")
check "candidate blocked from recruiter routes" 403 "$code"
code=$(req PUT /api/v1/candidate/profile "$REC" '{"headline":"x","summary":"y","location":"z","portfolio_url":"","open_to_work":true,"desired_roles":[],"work_mode":"Remote","notice_period":"","salary_min":null,"salary_max":null,"salary_currency":""}')
check "recruiter blocked from candidate routes" 403 "$code"

# Foreign CV id must read as 404 for another candidate.
CAND2=/tmp/e2e_cand2.txt
code=$(req POST /api/v1/auth/register "$CAND2" "{\"full_name\":\"Bob\",\"email\":\"bob+$STAMP@example.com\",\"password\":\"correct horse 9\",\"confirm_password\":\"correct horse 9\",\"role\":\"candidate\"}")
check "register second candidate" 201 "$code"
code=$(req GET "/api/v1/candidate/cvs/$CV_ID" "$CAND2")
check "foreign CV detail" 404 "$code"
code=$(req POST "/api/v1/candidate/jobs/$JOB_ID/apply" "$CAND2" "{\"cv_id\":$CV_ID,\"cover_note\":\"steal\"}")
check "foreign CV cannot be used to apply" 404 "$code"

echo "== CSRF =="
code=$(curl -s -o "$BODY" -w "%{http_code}" -X POST "$API/api/v1/candidate/skills" -b "$CAND" -H "Content-Type: application/json" -d '{"name":"Rust"}')
check "state change without Origin" 403 "$code"
code=$(curl -s -o "$BODY" -w "%{http_code}" -X POST "$API/api/v1/candidate/skills" -b "$CAND" -H "Origin: https://evil.example" -H "Content-Type: application/json" -d '{"name":"Rust"}')
check "state change from foreign Origin" 403 "$code"

echo "== closed job =="
code=$(req POST /api/v1/recruiter/jobs "$REC" "$JOB_JSON")
JOB2=$(jqv '.job.id')
req POST "/api/v1/recruiter/jobs/$JOB2/publish" "$REC" '{}' >/dev/null
code=$(req POST "/api/v1/recruiter/jobs/$JOB2/close" "$REC" '{}')
check "close job" 200 "$code"
code=$(req POST "/api/v1/candidate/jobs/$JOB2/apply" "$CAND" '{"cv_id":null,"cover_note":"late"}')
check "apply to closed job" 409 "$code"
check "closed code" "job_closed" "$(jqv '.error.code')"
code=$(req GET "/api/v1/candidate/jobs/$JOB2" "$CAND")
check "closed job hidden from detail" 404 "$code"

echo "== delete CV =="
code=$(req DELETE "/api/v1/candidate/cvs/$CV_ID" "$CAND")
check "delete CV" 204 "$code"
code=$(req GET /api/v1/candidate/cvs "$CAND")
check "CV list empty" "0" "$(jqv '.cvs | length')"
code=$(req DELETE "/api/v1/candidate/cvs/$CV_ID" "$CAND")
check "second delete" 404 "$code"

echo
echo "passed: $pass, failed: $fail"
[ "$fail" -eq 0 ]
