---
name: HomeHub Constitution
description: Core architectural rules for Fedora HomeHub
alwaysApply: true
---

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
- **Tier 2 (On-Demand):** `win-desktop` via passwordless SSH (`BatchMode yes`, `ConnectTimeout 4`). Always implement graceful local fallbacks when `win-desktop` is asleep.

## 6. Documentation & Vikunja Traceability
- Every feature must reference a Vikunja task ID (`[project#index] (e.g., [inbox#8] or [done inbox#8])`) in Git commits to trigger `scripts/post-commit-vikunja.py`.
- A task is only **Done** when `docs/ARCHITECTURE.md` and `docs/VISION.md` are updated to reflect the new baseline.

## 7. Continue Agent File-Writing Rules
- Always use Continue's built-in file tools (`create_new_file`, `edit_existing_file`, `read_file`) to read and write workspace files (`spec.md`, `plan.md`, `tasks.md`, and source code).
- When generating or updating `spec.md`, `plan.md`, or `tasks.md`, **always overwrite the entire file** cleanly so no old template placeholders remain.
- If outputting a Markdown document in chat, wrap the **entire document** in a single `~~~~markdown` fence (4 tildes) so internal triple-backtick code blocks never prematurely close the fence.

## 8. Anti-Hallucination & Atomic Ticket Rules
- **Verify Before Referencing:** Never guess file paths, `.git` internals, or third-party Go packages. Only reference files you have explicitly read or confirmed exist.
- **Standard Library First:** In Go, use ONLY the Go standard library unless an external module is already present in `go.mod`.
- **No Stubs or Placeholders:** Never write `// TODO` or `// Implement logic here` comments. Write complete, compilable code for the single active Vikunja ticket.
- **Native File Writes:** Always write `.md` files (`spec.md`, `plan.md`, `tasks.md`) using Continue's built-in file tools—never use custom MCP file tools.
- **Never Use Terminal for File Discovery:** Because Continue cannot capture stdout in Remote-SSH terminals, ALWAYS use native file tools (`file_glob_search`, `grep_search`, `ls`, `read_file`) to find and inspect files—never `run_terminal_command` (`ls`/`find`/`cat`).

### 9. Vikunja Listing & Output Formatting
- Use `vikunja_list` (e.g., `project: "Inbox"`) whenever listing tasks in a specific project or checking `Backlog` items; use `vikunja_board` only for active cross-project work (`Ready`, `In Progress`, `Verify & Document`).
- Never format Vikunja task lists as Markdown tables.
- Always present tasks grouped by Kanban bucket using bullet points with bold refs (e.g., `- **Inbox#11** — Task title`).
