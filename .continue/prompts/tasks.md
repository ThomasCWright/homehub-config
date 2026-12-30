---
name: tasks
description: Break plan.md into discrete child tickets in Vikunja Ready column and write tasks.md
alwaysApply: false
---
You are running the GitHub Spec Kit /tasks workflow.

User input:
{{{ input }}}

Follow these steps in order:

1. **Locate & Read Active `spec.md` and `plan.md`:**
   - If a folder or file path is provided in User input (e.g., `specs/<feature>/plan.md`), call `read_file` on that `plan.md` and its sibling `spec.md`.
   - Otherwise, call `file_glob_search` (`specs/**/plan.md`) to locate the active feature folder and read its `spec.md` and `plan.md`.

2. **Create Atomic Child Tickets in Vikunja FIRST (Do NOT preview tasks in chat—invoke `vikunja_create` directly):**
   - Immediately call `vikunja_create` **ONE AT A TIME** (4–6 atomic, single-file tasks ordered Backend Go -> Go Unit Tests -> Frontend HTML/JS -> Deployment) using the exact active `vikunja_refs` parent ref from `spec.md`.
   - Put `Spec:`, `Tasks:`, `Target File:`, and acceptance criteria inside each ticket's `description`.
   - **STOP your response once all `vikunja_create` calls have executed and returned real `<project#index>` refs.** Do NOT write `tasks.md` until Vikunja has returned real ticket IDs.

3. **Write `tasks.md` (Next Turn):**
   - Call `create_new_file` (`filepath: "<feature_dir>/tasks.md"`, `contents: "..."`) listing the ordered checklist using ONLY the real `<project#index>` refs returned by `vikunja_create`.
