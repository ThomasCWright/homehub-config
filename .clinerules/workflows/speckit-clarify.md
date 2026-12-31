---
description: Apply user clarifications or resolve ambiguities in the active feature spec and re-validate checklists/requirements.md.
handoffs:
  - label: Build Technical Plan
    agent: speckit-plan
    prompt: Create a plan for the spec.
    send: false
---

## User Input

Look at the accompanying text in the user's message outside this workflow block—that text contains the user's clarification rules, layout/calculation corrections, or target capability ref.
- **Do NOT look for a literal `$ARGUMENTS` variable.**
- **Do NOT write or edit Go, HTML, JS, or bash application code**—this workflow updates `specs/<capability>/spec.md` and `specs/<capability>/checklists/requirements.md` only.

## Outline

**Execution Mode:** Stay in **Act** mode and execute all steps end-to-end without pausing to ask interactive questions. Use the user's message plus informed defaults grounded in `docs/CONSTITUTION.md` and existing workspace files (`cmd/`, `dashboard/`).

### Step 1: Locate Active Spec & Load Context (`read_file`)
1. Read `.specify/feature.json` via `read_file` to get `feature_directory` (`specs/<capability>`). If `.specify/feature.json` is missing, inspect `specs/` via `list_files` and resolve the matching `specs/<capability>/` directory.
2. Read `docs/CONSTITUTION.md`, `specs/<capability>/spec.md`, and any existing implementation files referenced in `spec.md` (`cmd/<app>/main.go`, `dashboard/<app>.html`) via `read_file`.

### Step 2: Integrate User Clarifications & Resolve `[NEEDS CLARIFICATION]` Markers
1. **Apply Explicit User Instructions First:** Incorporate every correction, calculation rule, layout requirement, or scope exclusion (e.g., deferring items to a Backlog ticket) from the user's message directly into the appropriate sections of `specs/<capability>/spec.md` (`Overview`, `User Scenarios`, `Functional Requirements`, `Key Entities`, `Edge Cases`, `Success Criteria`).
2. **Remove Contradictions:** Delete or replace any older statements in `spec.md` that conflict with the user's updates so zero duplicate or contradictory rules remain.
3. **Resolve Any Remaining `[NEEDS CLARIFICATION]` Markers:** Replace any `[NEEDS CLARIFICATION]` placeholders using informed defaults grounded in `docs/CONSTITUTION.md` (Go `CGO_ENABLED=0`, SQLite, Caddy + `restorecon`, `Europe/London` wall-clock times, `>=48px` touch targets, `journald` logging) and record them under `## Clarifications` -> `### Session YYYY-MM-DD`.
4. **Save `specs/<capability>/spec.md`** using `write_to_file` or `replace_in_file`.

### Step 3: Re-Validate Spec Quality Checklist
1. If `specs/<capability>/checklists/requirements.md` exists, read it via `read_file` and update checkbox states (`[ ]` <-> `[x]`) in place to reflect the updated `spec.md`.

## Completion Report

Report completion to the user with:
- Updated `specs/<capability>/spec.md` path and summary of sections updated
- Confirmation that no application source code was modified
- Checklist pass summary and readiness for `/speckit-plan`
