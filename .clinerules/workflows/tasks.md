# Workflow: /tasks

Break `plan.md` into atomic child tickets in Vikunja's `Ready` column and write `specs/<capability>/tasks.md`.

1. **Read `spec.md` & `plan.md`:**
   - Read the target `specs/<capability>/plan.md` and its sibling `spec.md` (or locate them via `list_files` under `specs/`).

2. **Create Atomic Child Tickets in Vikunja (One at a Time):**
   - Break the plan into 4–6 small, atomic, single-file tasks ordered cleanly (Backend Go -> Go Unit Tests -> Frontend HTML/JS -> Deployment).
   - Call `create` on `vikunja` **one task at a time** using the active `vikunja_refs` parent ref from `spec.md` (e.g., `meta#7`).
   - Start every ticket `description` with:
     - `Spec: specs/<capability>/spec.md`
     - `Tasks: specs/<capability>/tasks.md`
     - `Target File: <exact workspace file path>`
     - Acceptance criteria.

3. **Write `specs/<capability>/tasks.md`:**
   - Write `specs/<capability>/tasks.md` listing the ordered `- [ ]` checklist using plain bold refs copied verbatim from each `create` tool response (e.g., `- [ ] **meta#26** — Implement Timing Calculations in Go Backend`).
   - **NEVER** generate Markdown URLs like `https://vikunja.example...` and **NEVER** renumber or increment ticket IDs.

