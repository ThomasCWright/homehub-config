# Fedora HomeHub Engineering Constitution (v6.4 Baseline)

## 1. Zero-Docker, Zero-Python & Native Execution
- **Never** propose or write Python (`*.py`), Node.js, Docker, Podman, Docker Compose, or Kubernetes solutions.
- All backend services and scripts must be written in **Go** (compiled as static `CGO_ENABLED=0` binaries in `/opt/homehub/`) or standard POSIX `bash`.

## 2. Persistence & Storage Rules
- Use single-file SQLite (`modernc.org/sqlite`) for application state.
- Store databases inside `~/homehub-config/<app>/` and ensure they are added to `.gitignore` and `scripts/nightly-backup.sh` (`03:30` GMT hot backup).

## 3. Web Serving & SELinux Constraints
- Caddy (`caddy.service`, Port 80) runs with `ProtectHome=true`. **Never** point Caddy directly to `/home/thomaswright/`.
- Frontend assets live in `~/homehub-config/dashboard/` and must be deployed to `/var/www/homehub` using `scripts/deploy-dashboard.sh` (which applies `restorecon` for `httpd_sys_content_t`).
- Backend APIs are reverse-proxied by Caddy via `/<service>/api/*` to `localhost:<port>`.

## 4. Accessibility First (Elderly Parents)
- Living-room UIs and voice workflows are designed for elderly users near a TV.
- Prioritize high-contrast typography, large touch/click targets, plain-English responses, wall-clock times (`Europe/London`), and acoustic echo cancellation (AEC) resilience.

## 5. Tiered Compute & Fail-Fast Networking
- **Tier 1 (Always-On):** Fedora Ryzen 9 PRO 8945HS / Radeon 780M (`localhost:11434`, `qwen2.5:3b` & `7b`).
- **Tier 2 (On-Demand):** `DAW` via passwordless SSH (`BatchMode yes`, `ConnectTimeout 4`). Always implement graceful local fallbacks when `DAW` is asleep.

## 6. Documentation & Vikunja Traceability
- Every feature must reference a composite Vikunja task ID (`[project#index]`, e.g., `[inbox#8]` or `[done inbox#8]`) in Git commits to trigger `/opt/homehub/vikunja-sync commit`.
- A task is only **Done** when `docs/ARCHITECTURE.md` and `docs/VISION.md` are updated to reflect the new baseline.

## 7. Anti-Hallucination & Atomic Execution
- **Inspect Files Directly:** Always use `read_files`, `search_codebase `, or `search_codebase ` to inspect workspace files and `.git` logs/status—never run shell commands just to read files or view `git log`/`git status` over Remote-SSH.
- **Verify Before Referencing:** Never guess file paths, `.git` internals, or third-party Go packages. Only reference files confirmed in the workspace.
- **Standard Library First:** In Go, use ONLY the Go standard library unless an external module is already present in `go.mod`.
- **No Stubs or Placeholders:** Never write `// TODO` or `// Implement logic here` comments. Write complete, compilable code for the single active Vikunja ticket.
- **In-Place Checklist Updates:** When marking a task complete in `specs/<capability>/tasks.md`, update the existing `- [ ] **<project#index>**` line to `- [x] **<project#index>**` in place—never append a duplicate line.
- **No `speckit` or `specify` CLI Execution:** There is NO `speckit` binary installed on this system—never run `speckit ...` or `specify ...` in the terminal. All Spec-Kit workflows are executed directly via `read_files`, `editor`, `editor`, `search_codebase `, and the `vikunja` MCP server.

## 8. Vikunja MCP Rules & Output Formatting
- Use `list` (e.g., `project: "Inbox"`) on the `vikunja` MCP server when listing tasks in a specific project or checking `Backlog` items; use `board` only for active cross-project work (`Ready`, `In Progress`, `Verify & Document`).
- **Destructive Actions Not Supported:** The `vikunja` MCP server cannot delete tasks or remove relations (`relate` only creates links). Never call `relate` when asked to delete or unlink a task—instruct the user to click **DELETE** in the Vikunja web UI (`http://192.168.0.119:3456`).
- Never format Vikunja task lists as Markdown tables; group tasks by Kanban bucket using bullet points with plain bold refs (e.g., `- **Inbox#11** — Task title`) and never generate Markdown URLs.
- **Root Parent Lineage:** When `pull` returns a `lineage` array, the last entry in `lineage` is the root baseline capability (e.g., `Meta: HomeHub Governance#2 — Dialysis Timer`). Always reuse that root capability's directory (`specs/<capability>/`) and include both the root ref and active ref in `vikunja_refs`.

## 9. Specification Directory & Parent Capability Rules
- **One Folder Per Core Capability:** Store specifications in permanent capability directories (`specs/<capability>/spec.md`, e.g., `specs/dialysis-timer/spec.md`). Never include Vikunja project names, ticket numbers, or auto-incrementing prefixes in folder names.
- **Always Reuse Parent Capability Folders:** Before creating a new directory under `specs/`, inspect `specs/` and check related/parent Vikunja tickets (via `search` / `relate`). If an existing capability folder already covers the domain (e.g., `specs/dialysis-timer/` for `meta#2`), you **MUST** reuse that parent folder (`specs/dialysis-timer/`). **Never** create sub-folders like `specs/dialysis-timer-mobile/` for refinements, bug fixes, or enhancements.
- **Additive Spec Refinements:** When updating an existing `specs/<capability>/spec.md` for a follow-up ticket, append the new `<project#index>` ref to `vikunja_refs` in YAML frontmatter, preserve the completed baseline requirements, and add clearly labeled refinement requirements (`FR-*`) for the new ticket.
