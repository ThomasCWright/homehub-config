---
description: Execute the implementation planning workflow using the plan template to generate design artifacts and move the Vikunja card to Ready.
handoffs:
  - label: Create Tasks
    agent: speckit-tasks
    prompt: Break the plan into atomic Vikunja tasks
    send: false
---

## User Input

Look at the accompanying text in the user's message outside this workflow block—that text (e.g., `meta#7` or `inbox#9`) is the target Vikunja ticket reference or planning guidance. Do **not** look for a literal `$ARGUMENTS` variable.

## Outline

**Execution Mode:** Stay in **Act** mode and execute all steps end-to-end without pausing to ask for confirmation or clarification. Use informed defaults grounded in `docs/CONSTITUTION.md` and existing workspace files (`cmd/`, `dashboard/`), and only stop if a mandatory external action fails.

### Step 1: Locate Feature Directory & Load Context (`read_file`)
1. Read `.specify/feature.json` via `read_file` to get `feature_directory` (`specs/<capability>`). If missing, infer `specs/<capability>` from the active Vikunja ticket's `lineage` via `pull` on `vikunja` MCP and write `.specify/feature.json`.
2. Read `specs/<capability>/spec.md`, `docs/CONSTITUTION.md`, `docs/ARCHITECTURE.md`, and `.specify/templates/plan-template.md` via `read_file`.
3. Read all existing workspace files referenced in `spec.md` (e.g., `cmd/<app>/main.go`, `dashboard/<app>.html`, `Caddyfile`, systemd units) via `read_file` so every path, port, route, and schema is verified against the live repo.

### Step 2: Check Sibling Tickets (`vikunja` MCP)
1. Call `search` on `vikunja` using the **single core domain noun** from the capability (e.g., `"dialysis"`) to confirm no active `Ready` or `In Progress` tickets conflict.
2. Resolve any remaining ambiguities in `spec.md` using informed defaults from `docs/CONSTITUTION.md` without pausing.

### Step 3: Generate Design Artifacts (`write_to_file`)
1. **Constitution Check (`docs/CONSTITUTION.md`):**
   - Static `CGO_ENABLED=0` Go binaries in `/opt/homehub/` or POSIX `bash` (zero Python, zero Docker/Node).
   - Single-file SQLite (`modernc.org/sqlite`) in `~/homehub-config/<app>/` + `.gitignore` + `scripts/nightly-backup.sh`.
   - Caddy (`ProtectHome=true`) serving static frontend from `/var/www/homehub` via `scripts/deploy-dashboard.sh` (`restorecon`) and reverse-proxying `/<service>/api/*` to `localhost:<port>`.
   - Elderly-parent accessibility (`Europe/London` wall-clock times, high contrast, `>=48px` touch targets, `journald` logging).
2. **Write Phase 0 & Phase 1 Artifacts (`write_to_file`):**
   - `specs/<capability>/research.md`: Technical decisions (`Decision`, `Rationale`, `Alternatives considered`).
   - `specs/<capability>/data-model.md`: SQLite schema, constrained fields (`Entity.field`), validation rules, and state transitions.
   - `specs/<capability>/contracts/`: HTTP JSON/SSE endpoints or config contracts (if external interfaces change).
   - `specs/<capability>/quickstart.md`: Exact `CGO_ENABLED=0 go build`, `go test ./...`, `scripts/deploy-dashboard.sh`, and `curl` verification commands.
3. **Write `specs/<capability>/plan.md` (`write_to_file`):** Fill all sections of `.specify/templates/plan-template.md` cleanly.

### Step 4: Advance Active Vikunja Ticket to `Ready` (`vikunja` MCP)
1. Extract the active `<project#index>` ref (first entry in `vikunja_refs` in `spec.md`, or from the user's message).
2. Call `push` on `vikunja` (`ref: "<project#index>"`, `bucket: "Ready"`).

## Completion Report

Report completion to the user with:
- Capability folder & `specs/<capability>/plan.md` path
- Generated design artifacts (`research.md`, `data-model.md`, `contracts/`, `quickstart.md`)
- Active Vikunja ref moved to `Ready`
- Readiness for `/speckit-tasks`
