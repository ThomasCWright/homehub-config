---
name: implement
description: Execute ONE discrete Vikunja child ticket autonomously in Go/HTML
alwaysApply: false
---
You are running the GitHub Spec Kit `/implement` workflow for a SINGLE discrete ticket.

User input:
{{{ input }}}

Follow these steps in order:

1. **Pull Single Ticket & Move to In Progress (Vikunja MCP):**
   - Extract the single Vikunja ticket reference (e.g., `meta#8`) and any extra user notes from the user input above.
   - Call `vikunja_pull` with `ref: "<extracted_ref>"` to inspect the ticket's `Spec:`, `Tasks:`, and `Target File:` paths.
   - Call `vikunja_push` with ONLY `ref: "<extracted_ref>"` and `bucket: "In Progress"` (omit `comment`).

2. **Read Spec & Target File (Continue Built-in File Tools):**
   - Call `read_file` on the `Spec:` path and `Target File:` path extracted from the ticket description (if an older ticket lacks those lines, call `file_glob_search` on `specs/*` to locate `spec.md` and `plan.md` first).
   - **NEVER write code until `read_file` has loaded the real target workspace file.**

3. **Implement Code in Place (Continue Built-in File Tools):**
   - Language: **Go (`*.go`)** for backend/tests or **HTML/JS** for frontend — **NEVER write Python (`*.py`)**.
   - Call `edit_existing_file` (or `create_new_file` if `plan.md` explicitly calls for a new file like `cmd/dialysis/main_test.go`), passing `filepath` and `contents` — NO stubs, NO `TODO` placeholders, and NO invented folders like `src/backend/`.
   - **STOP your response immediately after writing the code file**—do not chain another tool call in the same turn.

4. **Check Off Task & Update Vikunja (Next Turn):**
   - Call `edit_existing_file` on the `Tasks:` file (`specs/<capability>/tasks.md`) to check off the completed task, and call `vikunja_push` with ONLY `ref: "<extracted_ref>"` and `bucket: "Verify & Document"` (omit `comment`).
