"""Domain services for the AI pipeline.

Phase 1 ships no ML logic yet. Later phases add:

- `cv_parser`      — extract structured sections, skills and experience from CVs
- `skill_mapper`   — normalise skills against a controlled vocabulary
- `matcher`        — score candidate/job fit and explain skill gaps

Each service should be a plain class or module of pure functions with its own
tests, so the FastAPI layer stays a thin transport.
"""
