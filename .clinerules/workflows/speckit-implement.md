---
description: Execute ONE discrete Vikunja child ticket cleanly in Go or HTML/JS and advance it to Verify & Document.
---

## User Input

Look at the accompanying text in the user's message outside this workflow block—that text may specify a target Vikunja ref (e.g., `meta#26`) or omit it (to run the first unchecked item in `tasks.md`). Do **not** look for a literal `$ARGUMENTS` variable.

## Outline

**Execution Mode:** Stay in **Act** mode and execute all steps end-to-end without pausing to ask for confirmation or clarification. Use informed defaults grounded in `docs/CONSTITUTION.md` and existing workspace files (`cmd/`, `dashboard/`), and only stop if a mandatory external action or `go test` fails.

### Step 1: Locate Feature Directory & Single Active Ticket (`read_file`)
1. Read `.specify/feature.json` via `read_file` to get `feature_directory` (`specs/<capability>`).
2. Read `specs/<capability>/tasks.md` and `docs/CONSTITUTION.md` via `read_file`.
3. **Identify the Single Active Ticket:**
   - If the user's message specifies a Vikunja ref (e.g., `meta#26`), target that ref.
   - Otherwise, automatically select the **first unchecked `- [ ] **<project#index>**`** item in `tasks.md`.
4. **Single-Ticket Scope:** Execute **ONLY ONE** Vikunja child ticket per `/speckit-implement` invocation unless the user explicitly asks to batch multiple tickets.

### Step 2: Pull Vikunja Ticket & Move to `In Progress` (`vikunja` MCP)
1. Call `pull` on `vikunja` for the active `<project#index>` ref.
2. Call `push` on `vikunja` (`ref: "<project#index>"`, `bucket: "In Progress"`).

### Step 3: Load Implementation Context (`read_file`)
1. Read `Spec:`, `Target File:`, and acceptance criteria from the pulled Vikunja ticket description.
2. Read `specs/<capability>/spec.md`, `specs/<capability>/plan.md`, and any existing `data-model.md`, `contracts/`, `research.md`, or `quickstart.md` via `read_file`.
3. Read the target workspace file(s) via `read_file` before making any edits.
4. Check `.gitignore` via `read_file` to ensure any SQLite `*.db` files or compiled test binaries (`*.test`, `*.out`) are excluded.

### Step 4: Implement Complete Code in Place (`docs/CONSTITUTION.md`)
1. **Language & Stack:** **Go (`*.go`, standard library + existing `go.mod` modules only, `CGO_ENABLED=0`)** for backend/tests, **HTML/CSS/JS** for `dashboard/`, or **POSIX `bash`** for scripts — **NEVER Python (`*.py`), Node.js, or Docker**.
2. **Complete Code Only:** Write complete, compilable, tested code for the single target file using `write_to_file` or `replace_in_file`—zero `// TODO` stubs or placeholder comments.
3. **Verification:** Run `go test ./...` / `CGO_ENABLED=0 go build` (for Go changes) or verify syntax/deployment readiness (for `dashboard/` or `scripts/`) before marking the task done.

### Step 5: Check Off Task In Place & Advance Ticket to `Verify & Document`
1. **In-Place Replacement Only:** Use `replace_in_file` on `specs/<capability>/tasks.md` to change the exact line `- [ ] **<project#index>**` to `- [x] **<project#index>**` in place. **NEVER** append a duplicate line.
2. Call `push` on `vikunja` (`ref: "<project#index>"`, `bucket: "Verify & Document"`).
3. Output the exact ready-to-run `git commit` command including `[<project#index>]` (or `[done <project#index>]` if closing) so `/opt/homehub/vikunja-sync commit` logs the commit automatically.

## Completion Report

Report final status with:
- Completed Vikunja ref (`<project#index>`) moved to `Verify & Document`
- Modified/created workspace file(s) and test/build verification output
- Updated `tasks.md` status (`[x]`) and next unchecked ticket in queue
- Ready-to-run `git commit` command with `[<project#index>]` tag
