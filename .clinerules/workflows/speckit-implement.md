---
description: Execute ONE discrete Vikunja child ticket cleanly in Go, HTML/JS, or Bash, verify all Acceptance Criteria, and advance only when passing.
---

## User Input

Inspect the user's message outside this workflow block for a target Vikunja ref (e.g., `meta#30` or `Meta: HomeHub Governance#30`). If omitted, target the first unchecked `- [ ]` task in `specs/<capability>/tasks.md`. Do **not** look for a literal `$ARGUMENTS` variable.

## Execution Rules (Ask Over Guessing)

- **Single-Ticket Scope:** Execute **ONLY ONE** Vikunja child ticket per `/speckit-implement` invocation.
- **Stop & Ask on Ambiguity or Truncation:** Do **NOT** invent defaults or reconstruct missing code from memory. If the Vikunja ticket lacks Acceptance Criteria, `specs/<capability>/` is missing a schema/contract detail, an edit target is ambiguous, or `read_files` output is truncated, **halt immediately and call `ask_question`** with specific questions before modifying any file.

### Step 1: Locate Feature Directory & Single Active Ticket (`read_files`)
1. Read `.specify/feature.json` via `read_files` to get `feature_directory` (`specs/<capability>`).
2. Read `specs/<capability>/tasks.md` and `docs/CONSTITUTION.md` via `read_files`.
3. **Identify the Single Active Ticket:**
   - Match the user-specified ref (e.g., `meta#30` -> `Meta: HomeHub Governance#30`) against the `ref:` line under each task in `specs/<capability>/tasks.md`, or pick the first unchecked `- [ ]` task.

### Step 2: Pull Vikunja Ticket & Move to `In Progress` (`vikunja` MCP)
1. Call `vikunja__pull` on the active `<project#index>` ref.
2. Verify the ticket description contains clear `Target File` and `Acceptance Criteria`. If missing or ambiguous, **stop and call `ask_question`** before moving the card.
3. Call `vikunja__push` (`ref: "<project#index>"`, `bucket: "In Progress"`).

### Step 3: Load Implementation Context (`read_files`)
1. Read `specs/<capability>/spec.md`, `specs/<capability>/plan.md`, and any existing `data-model.md`, `contracts/`, `research.md`, or `quickstart.md` via `read_files`.
2. Read the target workspace file(s) via `read_files` before making any edits. Confirm no file output is truncated.
3. Check `.gitignore` via `read_files` to confirm SQLite `*.db` files and test binaries are excluded.

### Step 4: Implement Complete Code in Place (`docs/CONSTITUTION.md`)
1. **Language & Stack:** **Go (`*.go`, standard library + existing `go.mod` modules only, `CGO_ENABLED=0`)** for backend/tests, **HTML/CSS/JS** for `dashboard/`, or **POSIX `bash`** for scripts — **NEVER Python (`*.py`), Node.js, or Docker**.
2. **Surgical Edits & Complete Code:** Keep `editor` calls small (under ~80 lines per call) so arguments never truncate. Write complete, compilable code with zero `// TODO` stubs.

### Step 5: Mandatory Acceptance Criteria Verification Gate (Hard Blocker)
Before touching `tasks.md` or advancing the ticket out of `In Progress`:
1. Execute live verification commands (`run_commands`) for **every** Acceptance Criterion in the Vikunja ticket and `spec.md`:
   - **Go / Backend:** Run `CGO_ENABLED=0 go build` / `go test ./...` and live `curl -sf` or SQLite schema checks.
   - **Frontend (`dashboard/`):** Run `scripts/deploy-dashboard.sh`, verify HTTP `200`, confirm `<script>` and `<style>` open/close tag counts match, and confirm zero raw JS/CSS renders outside tags.
2. **If any check fails:** Fix and re-run, or call `ask_question` if blocked. **NEVER** mark `[x]` or advance the ticket with a failing or skipped test.
3. Post the exact test commands and passing outputs to the Vikunja ticket via `vikunja__push` (`comment` field) while keeping it in `In Progress` (or alongside the target bucket move below).

### Step 6: Update `tasks.md` First & Advance Vikunja Ticket
1. **Update `tasks.md` In Place:** Use `editor` on `specs/<capability>/tasks.md` to change `- [ ]` to `- [x]` and `status: ready` to `status: done` on the matching task block. **NEVER** append duplicate lines.
2. **Advance Ticket:** Call `vikunja__push` to move `<project#index>` to `Done` (if all Acceptance Criteria and live checks passed) or `Verify & Document` (if awaiting manual visual/hardware sign-off), including the verification summary in the comment.
3. Output the exact ready-to-run `git commit` command including `[done <project#index>]` (or `[<project#index>]`).

## Completion Report

Report final status with:
- Completed Vikunja ref (`<project#index>`) and new bucket (`Done` or `Verify & Document`)
- Modified/created workspace file(s)
- Exact Acceptance Criteria test commands executed and their passing outputs
- Updated `tasks.md` status (`[x]`) and next unchecked ticket in queue
- Ready-to-run `git commit` command
