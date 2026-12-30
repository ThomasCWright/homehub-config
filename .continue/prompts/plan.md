---
name: plan
description: Generate technical plan.md from spec.md and move Vikunja ticket to Ready
alwaysApply: false
---
You are running the GitHub Spec Kit `/plan` workflow.

User input:
{{{ input }}}

Follow these steps in order:

1. **Read Template, Spec & Existing Code (Continue Built-in File Tools):**
   - Extract the feature folder (`specs/<capability>/`), Vikunja ref, and any extra user instructions from the user input above.
   - Use attached `@spec.md` / `@plan-template.md` context if provided; otherwise read `.specify/templates/plan-template.md` and `specs/<capability>/spec.md` via `read_file`.
   - Use `file_glob_search` and `read_file` to inspect existing workspace files referenced in `spec.md` (never use `run_terminal_command` to search for files).

2. **Check Sibling Tickets & Technical Completeness:**
   - Call `vikunja_search` with the feature's domain keyword to ensure no active or overlapping tickets conflict with this plan.
   - If `spec.md` has unresolved `[NEEDS CLARIFICATION]` markers or critical architectural choices cannot be determined from existing files, **STOP** and ask 2–4 concise questions with recommended defaults before writing `plan.md`.

3. **Write `plan.md` (Continue Built-in File Tool):**
   - Use `create_new_file` (or `edit_existing_file` if `plan.md` already exists), passing `filepath: "specs/<capability>/plan.md"` and `contents: "<full markdown>"`, obeying the HomeHub Constitution.
   - Cover Architecture & File Impact, Data Models/Interfaces, Implementation Phases, and Verification Strategy.
   - **STOP your response immediately after `create_new_file` completes**—do not call `vikunja_push` in the same turn.

4. **Update Vikunja (Vikunja MCP — Next Turn):**
   - Once `plan.md` is saved, call `vikunja_push` (`ref` from `spec.md`'s active `vikunja_refs`, `bucket: "Ready"`, `comment: "Technical plan generated in Spec Kit"`) as its own single tool call, then summarize the architecture in 3 bullet points.
