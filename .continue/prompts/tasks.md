---
name: tasks
description: Break plan.md into discrete child tickets in Vikunja Ready column via MCP
alwaysApply: false
---
You are running the GitHub Spec Kit `/tasks` workflow. Use ONLY the `HomeHub Vikunja & SpecKit` MCP tools (`workspace_read`, `workspace_write`, `vikunja_create`).
1. Call `workspace_read` on the active `specs/00X-.../plan.md` and `specs/00X-.../spec.md`.
2. Break the plan into small, atomic, single-file tasks (each implementable in one focused turn without stubs).
3. For each atomic task, call `vikunja_create` (`parent_ref`, `title`, `description`) so each task becomes a discrete child ticket in Vikunja's `Ready` bucket.
4. Call `workspace_write` to write the summary checklist with the created `<project#index>` ticket IDs into `specs/00X-.../tasks.md`, then stop.
