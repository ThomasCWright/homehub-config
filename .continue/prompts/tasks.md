---
name: tasks
description: Break plan.md into discrete child tickets in Vikunja Ready column
alwaysApply: false
---
You are running the GitHub Spec Kit `/tasks` workflow.

User input:
{{{ input }}}

Follow these steps in order:

1. **Read Spec & Plan (Continue Built-in File Tools):**
   - Read the active `specs/<feature_dir>/plan.md` and `specs/<feature_dir>/spec.md`.

2. **Completeness Check:**
   - If `plan.md` lacks exact target file paths or acceptance criteria needed to define single-file atomic tasks, **STOP** and ask 2–3 concise questions before creating tickets. Otherwise, proceed immediately.

3. **Create Atomic Child Tickets (Vikunja MCP):**
   - Break the plan into small, atomic, single-file tasks (each implementable in one focused turn without stubs).
   - For each atomic task, call `vikunja_create` (`parent_ref` from `spec.md`, `title`, `description`) so each task becomes a discrete child ticket in Vikunja's `Ready` bucket.

4. **Write `tasks.md` (Continue Built-in File Tool):**
   - Use Continue's built-in `create_new_file` tool to write the ordered checklist with the created `<project#index>` ticket refs into `specs/<feature_dir>/tasks.md`, then stop.
