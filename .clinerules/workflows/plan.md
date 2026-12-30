# Workflow: /plan

Generate a grounded technical `plan.md` from `spec.md` and move the Vikunja ticket to `Ready`.

1. **Read Template, `spec.md` & Existing Source Files:**
   - Read `.specify/templates/plan-template.md` (if present), the target `specs/<capability>/spec.md`, and all existing workspace files listed in `spec.md` so the plan is 100% grounded in real paths, ports, and routes.

2. **Check Sibling Tickets & Completeness:**
   - Call `search` on `vikunja` with the feature's domain keyword to confirm no active tickets conflict.
   - If `spec.md` has unresolved `[NEEDS CLARIFICATION]` markers or missing architectural details, **STOP** and ask 2–4 concise questions before writing `plan.md`.

3. **Write `specs/<capability>/plan.md`:**
   - Write a complete technical plan obeying `.clinerules/homehub-constitution.md` (Go `CGO_ENABLED=0` binaries in `/opt/homehub/`, SQLite via `modernc.org/sqlite`, Caddy `/var/www/homehub` + `restorecon`, zero Docker, zero Python).

4. **Update Vikunja:**
   - Call `push` on `vikunja` (`ref` from `spec.md`'s active `vikunja_refs`, `bucket: "Ready"`).
