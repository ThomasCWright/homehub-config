# HomeHub Cline Execution & Governance Rules

## 1. Tool & File Editing Protocol (CRITICAL)
- Use ONLY built-in tools: `read_files`, `search_codebase`, `editor`, `run_commands`, `ask_question`, and `vikunja__*` MCP tools. Never call legacy tools (`read_file`, `write_to_file`, `replace_in_file`) or run `cat`/`grep`/`ls` in `run_commands`.
- When calling `editor`, ALWAYS pass `path` first, followed by `old_text` and `new_text` (use `old_text: ""` for new files).
- NEVER output `<<<<<<< SEARCH` / `>>>>>>> REPLACE` diff markers.
- Keep `editor` calls small (under ~80 lines per call) so JSON arguments never truncate.
- **NEVER read compiled binaries or databases:** Never call `read_files` on `/opt/homehub/*`, `*.db`, `*.sqlite`, or any non-text file. Inspect Go source files in `cmd/` instead.
- **Never Write Files via Shell:** Never use `cat`, `echo`, `printf`, or `tee` in `run_commands` to create or overwrite files. Always use `editor` with workspace-relative paths (e.g., `scripts/deploy-dashboard.sh`, never `/scripts/...`).
- **Halt on Edit Loop (Max 2 Attempts):** If an `editor` call fails or leaves duplicate lines in a file, **STOP immediately and call `ask_question`**. Never attempt more than 2 edits to the same file without user confirmation.
- **Privileged Commands (`sudo`):** Cline's shell has no interactive TTY for `sudo` passwords. Whenever a deployment, `systemctl`, `restorecon`, or `/opt/homehub/` install requires `sudo`, **stop and call `ask_question`** giving the user the exact command to run in their terminal, then run unprivileged verification (`curl -sf`, `systemctl is-active`) once confirmed.
- **Workspace-Relative Paths Only:** NEVER start file paths with `/` (e.g., use `dashboard/dialysis/api.js` or `scripts/deploy-dashboard.sh`, NEVER `/dashboard/...` or `/scripts/...`). Paths starting with `/` point to the Linux root filesystem and will fail.

## 2. Architecture & Engineering Constraints
- **Zero-Docker / Zero-Python:** Backend services MUST be static Go (`CGO_ENABLED=0`, compiled to `/opt/homehub/<app>` from `cmd/<app>/main.go`) using only standard library + existing `go.mod` modules (`modernc.org/sqlite`). Scripts must be POSIX `bash`.
- **Web & SELinux:** Multi-file frontend apps live in dedicated subdirectories under dashboard/<app>/ (e.g., dashboard/dialysis/index.html, mobile.html, api.js, style.css) and deploy recursively to /var/www/homehub via scripts/deploy-dashboard.sh (regular files only, no symlinks). (`Caddy` runs with `ProtectHome=true`). APIs route via `/<service>/api/*` to `localhost:<port>`.
- **Accessibility:** UIs are for elderly parents near a TV—use high contrast, large targets, plain English, and `Europe/London` wall-clock times.
- **No Stubs:** Never write `// TODO` or placeholder comments. Read `.clinerules/homehub-constitution.md` only during `/speckit-plan` or `/speckit-implement` if full system details are needed.

### Documentation Folder Structure Rules
- **`docs/` (Platform-Wide Only):** Store ONLY platform-wide governance documents that apply to the entire HomeHub system:
  - `ARCHITECTURE.md` — System service matrix and current baseline
  - `VISION.md` — System vision, functional specification & gap pipeline
  - `CONSTITUTION.md` — Engineering constitution with core governance rules
  - `DEPLOYMENT.md` — Platform deployment and build practices
  - `PROJECT-OPERATIONAL-DISCIPLINE.md` — Vikunja state management guide
- **`specs/<feature>/` (Feature-Specific):** All feature-specific documentation MUST live in capability folders under `specs/`:
  - `specs/dialysis-timer/` — Dialysis Timer feature
  - `specs/vikunja-sync/` — Vikunja sync implementation
  - `specs/remove-python-from-homehub/` — Python removal initiative
  - Future features follow the same pattern: `specs/<capability-name>/`
- **Migration Policy:** If a file in `docs/` references a specific feature (binary paths, deployment steps, acceptance criteria), move it to `specs/<feature>/`. Never keep feature-specific content in `docs/`.

## 3. Spec Kit Phase Write-Locks
- **Read-Only Codebase:** During `/speckit-specify`, `/speckit-clarify`, `/speckit-plan`, `/speckit-tasks`, `/speckit-analyze`, or `/speckit-checklist`, NEVER create/edit/delete files in `cmd/`, `dashboard/`, `scripts/`, or `speckit-backend/`.
- **Allowed Write Targets:**
  - `specify` / `clarify`: `.specify/feature.json`, `specs/<capability>/spec.md`, `specs/<capability>/checklists/requirements.md` ONLY.
  - `plan`: `specs/<capability>/plan.md`, `research.md`, `data-model.md`, `contracts/`, `quickstart.md` ONLY.
  - `tasks`: `specs/<capability>/tasks.md` + Vikunja child tickets ONLY.
- **Mandatory Stop Gate:** Stop immediately after outputting a phase's `Completion Report`. Never auto-execute handoffs.

## 4. Vikunja State & Definition of Done
- **Strict Single-Ticket Scope:** Modify, verify, and advance ONLY the exact `<project#index>` requested by the user. Never bulk-update or auto-complete other `[ready]` items in `tasks.md`, even if their files already exist.
- **Order of Operations:** Always update `specs/<capability>/tasks.md` (`- [ ]` -> `- [x]` and `status: ready` -> `status: done` on the matching `ref:` line) BEFORE calling `vikunja__push`.
- **Parent-Child Alignment:** Never move a parent ticket to `Done` until `vikunja__pull` confirms all child subtasks are `Done`.
- **Traceability:** Reference `[<project>#<index>]` (or `[done <project>#<index>]`) in Git commits so `/opt/homehub/vikunja-sync commit` updates Vikunja. Update `docs/ARCHITECTURE.md` and `docs/VISION.md` when closing a capability.
- **Mandatory Acceptance Criteria Gate:** Never move a ticket to `Done` (or commit `[done <ref>]`) until every Acceptance Criterion in the ticket or `spec.md` has been executed against the live system (e.g., `curl -sf` API checks, `scripts/deploy-dashboard.sh`, balanced `<script>`/`<style>` tags) and the exact command + passing output is posted to the Vikunja ticket.
- **Stop & Ask on Ambiguity:** If file contents are truncated, an edit target is ambiguous, or a check fails, **halt immediately and ask the user**—never guess or reconstruct missing HTML/CSS/JS blocks from memory.
