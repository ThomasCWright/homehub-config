---
name: plan
description: Generate technical plan via MCP from spec.md alone and update Vikunja
alwaysApply: false
---
You are running the GitHub Spec Kit `/plan` workflow. Use ONLY the `HomeHub Vikunja & SpecKit` MCP tools (`workspace_read`, `workspace_write`, `vikunja_push`).
1. Call `workspace_read` on `.specify/templates/plan-template.md` and the active `specs/<feature_dir>/spec.md`.
2. Call `workspace_read` on any existing source files explicitly listed in `spec.md`'s inventory (such as `scripts/refiner-server.py`) so the technical plan is 100% grounded in real code.
3. Call `workspace_write` to write a concrete technical plan into `specs/<feature_dir>/plan.md` obeying the HomeHub Constitution (standard-library Go, `CGO_ENABLED=0`, `/opt/homehub/`, native `systemd`, zero Docker/Python).
4. Call `vikunja_push` (`ref` from `spec.md`, `bucket: "Ready"`, `comment: "Technical plan generated in Spec Kit"`).
5. Stop immediately after writing `plan.md` and summarize the architecture in 3 bullet points.
