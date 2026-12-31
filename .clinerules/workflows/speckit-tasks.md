---
description: Generate an actionable, dependency-ordered tasks.md and create atomic child tickets in Vikunja's Ready column.
handoffs:
  - label: Analyze For Consistency
    agent: speckit-analyze
    prompt: Run a project analysis for consistency
    send: false
  - label: Implement Next Ticket
    agent: speckit-implement
    prompt: Implement the next unchecked Vikunja ticket in tasks.md
    send: false
---

## User Input

Look at the accompanying text in the user's message outside this workflow block—that text (e.g., `meta#7` or `inbox#9`) is the target Vikunja ticket reference or task breakdown guidance. Do **not** look for a literal `$ARGUMENTS` variable.

## Outline

**Execution Mode:** Stay in **Act** mode and execute all steps end-to-end without pausing to ask for confirmation or clarification. Use informed defaults grounded in `docs/CONSTITUTION.md` and existing workspace files (`cmd/`, `dashboard/`), and only stop if a mandatory external action fails.

### Step 1: Load Feature Directory & Design Artifacts (`read_file`)
1. Read `.specify/feature.json` via `read_file` to get `feature_directory` (`specs/<capability>`).
2. Read `specs/<capability>/plan.md`, `specs/<capability>/spec.md` (for the active parent `vikunja_refs` entry), `docs/CONSTITUTION.md`, and `.specify/templates/tasks-template.md` via `read_file`.
3. Read any optional artifacts present in `specs/<capability>/` (`data-model.md`, `contracts/`, `research.md`, `quickstart.md`) via `read_file`.

### Step 2: Decompose Plan into Atomic Single-File Tasks
1. Group tasks cleanly across phases (`Phase 1: Setup/Schema` -> `Phase 2: Foundational` -> `Phase 3+: User Stories P1, P2...` -> `Final Phase: Deployment & Docs`), ordered within each story as:
   **Backend Go (`*.go`) -> Go Unit Tests (`*_test.go`) -> Frontend HTML/JS (`dashboard/*.html`) -> Deployment/Systemd/Docs**.
2. Keep tasks atomic (typically 4–8 discrete tasks total, each targeting **one exact workspace file** so `/speckit-implement` can execute and commit one ticket cleanly).
3. If `data-model.md` defines constrained fields, cite `data-model.md` (`Entity.field`) explicitly in the implementing task.

### Step 3: Create Atomic Child Tickets in Vikunja (`vikunja` MCP — One at a Time)
1. Using the active parent ref from `spec.md`'s `vikunja_refs` (e.g., `meta#7`), call `create` on `vikunja` **one task at a time** in execution order (putting each child ticket in `Ready`).
2. Start every ticket `description` with:
   ```text
   Spec: specs/<capability>/spec.md
   Tasks: specs/<capability>/tasks.md
   Target File: <exact workspace file path>
   Acceptance Criteria: <concise testable criteria>
   ```
3. Capture the exact `<project#index>` ref returned by each `create` tool response verbatim.

### Step 4: Write `specs/<capability>/tasks.md` (`write_to_file`)
1. Follow `.specify/templates/tasks-template.md` for phase headers, story goals, independent test criteria, and dependency notes.
2. **CRITICAL CHECKLIST FORMAT (HomeHub + Spec-Kit):** Every task line MUST use the exact `<project#index>` ref returned by Vikunja in plain bold text:
   ```markdown
   - [ ] **meta#26** [P?] [US1?] Implement Timing Calculations in `cmd/dialysis/main.go`
   ```
3. **STRICT RULES:**
   - **NEVER** generate Markdown URLs like `[meta#26](https://...)`.
   - **NEVER** guess, renumber, or increment ticket IDs—copy each ref verbatim from the `create` response.
   - Always include the exact target file path in every task line.

## Completion Report

Output path to generated `tasks.md` and summary:
- Parent Vikunja ref and list of created child Vikunja refs
- Total task count and breakdown per user story / phase
- Parallel opportunities (`[P]`) and MVP scope (User Story 1)
- Next step: run `/speckit-analyze` or `<project#index> /speckit-implement`
