---
name: HomeHub Constitution
description: Core architectural rules for Fedora HomeHub
alwaysApply: true
---

# Fedora HomeHub Engineering Constitution (v6.4 Baseline)

## 1. Zero-Docker & Native Execution
- **Never** propose Docker, Podman, Docker Compose, or Kubernetes solutions.
- All control-plane services run natively on Fedora (`192.168.0.119`) via `systemd` units (`/etc/systemd/system/`).
- Custom backend services must be compiled as static Go binaries (`CGO_ENABLED=0`) placed in `/opt/homehub/` and managed via `systemd`.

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
- When generating or updating `spec.md`, `plan.md`, or `tasks.md`, **always overwrite the entire file** using `create_new_file` (never leave old template placeholders behind, and never use partial diffs on template files).
- If outputting a Markdown document in chat, wrap the **entire document** in a single `~~~~markdown` fence (4 tildes) so internal triple-backtick code blocks never prematurely close the fence.

## 8. Anti-Hallucination & Grounding Rules
- **Verify Before Referencing:** Never guess file paths, `.git` internals, or third-party Go packages. Only reference files you have explicitly read or confirmed exist.
- **Standard Library First:** In Go, use ONLY the Go standard library unless an external module is already present in `go.mod`. Never invent `https://github.com...` imports.
- **No Stubs or Placeholders:** Never write `// TODO` or `// Implement logic here` comments. Write complete, compilable implementations or ask for clarification first.

## 8. Anti-Hallucination & Atomic Ticket Rules
- **Verify Before Referencing:** Never guess file paths, `.git` internals, or third-party Go packages. Only reference files you have explicitly read or confirmed exist.
- **Standard Library First:** In Go, use ONLY the Go standard library unless an external module is already present in `go.mod`.
- **No Stubs or Placeholders:** Never write `// TODO` or `// Implement logic here` comments. Write complete, compilable code for the single active Vikunja ticket.
- **Instant File Writes:** Always write `.md` files (`spec.md`, `plan.md`, `tasks.md`) directly via the `workspace_write` MCP tool—never output Markdown blocks expecting the user to click `Apply`.
