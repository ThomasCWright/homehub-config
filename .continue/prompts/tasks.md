---
name: tasks
description: Break plan.md into discrete child tickets in Vikunja Ready column
alwaysApply: false
---
You are running the GitHub Spec Kit `/tasks` workflow. DO NOT write implementation code yet.
1. Read `.specify/templates/tasks-template.md`, the active `specs/*/plan.md`, and `specs/*/spec.md`.
2. Break the plan into small, atomic, single-file tasks (each implementable in one focused session without stubs).
3. For each atomic task, run `/opt/homehub/vikunja-sync create <parent_ref> "<T001: Short Title>" "<Exact file path, acceptance criteria, and constraints>"` using the terminal tool so each task becomes a discrete child ticket in Vikunja's `Ready` bucket.
4. Also write the summary checklist into the active `specs/*/tasks.md` using `create_new_file` with the created `<project#index>` ticket IDs, then stop.
