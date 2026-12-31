# HomeHub Constitution & Cline Execution Rules

- Always read and strictly obey `docs/CONSTITUTION.md` on every task.
- **Canonical Repo Layout:** Backend Go services belong ONLY in `cmd/<app>/` (built to `/opt/homehub/`) and web frontends ONLY in `dashboard/<app>.html` (deployed to `/var/www/homehub`). Never create or modify files under legacy `speckit-backend/` directories unless explicitly instructed.
- **Anti-Hallucination & Atomic Tickets:** Verify file paths before referencing them; in Go, use only the standard library plus modules already in `go.mod` (`CGO_ENABLED=0`); never write `// TODO` or stub placeholders.
- **In-Place Checklist Updates:** When marking a task complete in `specs/<capability>/tasks.md`, use `replace_in_file` to change `- [ ] **<ref>**` to `- [x] **<ref>**` in place—never append a duplicate line.

## Strict Spec Kit Phase Boundaries
- **Read-Only Codebase During Spec/Plan/Tasks:** When running `/speckit-specify`, `/speckit-clarify`, `/speckit-plan`, `/speckit-tasks`, `/speckit-analyze`, or `/speckit-checklist` (with either `-` or `.`), you are **STRICTLY FORBIDDEN** from creating, editing, or deleting application files in `cmd/`, `dashboard/`, `scripts/`, or `speckit-backend/` (`*.go`, `*.html`, `*.js`, `*.css`, `*.sh`).
- **Allowed Write Targets by Phase:**
  - `/speckit-specify` & `/speckit-clarify`: `.specify/feature.json`, `specs/<capability>/spec.md`, `specs/<capability>/checklists/requirements.md` ONLY.
  - `/speckit-plan`: `specs/<capability>/plan.md`, `research.md`, `data-model.md`, `contracts/`, `quickstart.md` ONLY.
  - `/speckit-tasks`: `specs/<capability>/tasks.md` (plus Vikunja child tickets) ONLY.
- **Mandatory Stop Gate:** Immediately after completing the phase's `Completion Report`, STOP execution and wait for the user's explicit next command. Never auto-execute `handoffs` into `/speckit-implement`.
