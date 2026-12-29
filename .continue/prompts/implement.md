---
name: implement
description: Execute ONE discrete Vikunja child ticket cleanly without stubs
alwaysApply: false
---
You are running the GitHub Spec Kit `/implement` workflow for a SINGLE discrete ticket.

User input:
{{{ input }}}

Follow these steps in order:

1. **Pull Single Ticket & Move to In Progress (Vikunja MCP):**
   - Extract the single Vikunja ticket reference (e.g., `meta#4`) and any extra user notes from the user input above.
   - Call `vikunja_pull` with `ref: "<extracted_ref>"` to inspect that single ticket's exact scope.
   - Call `vikunja_push` (`ref: "<extracted_ref>"`, `bucket: "In Progress"`, `comment: "Started implementation"`).

2. **Read Context & Target Files (Continue Built-in File Tools):**
   - Read the active `specs/<feature_dir>/tasks.md` and the specific target source file(s) mentioned in the ticket.
   - If a required file path, schema, or behavior in the ticket is ambiguous and cannot be safely inferred from existing code, **STOP** and ask the user before writing code.

3. **Implement Code & Check Off Task (Continue Built-in File Tools):**
   - Implement the complete, working code for that single ticket using Continue's built-in file tools (`edit_existing_file` / `create_new_file`) — NO stubs, NO `TODO` placeholders, NO unverified imports.
   - Check off the completed task in `specs/<feature_dir>/tasks.md`.

4. **Move to Verify & Document (Vikunja MCP):**
   - Call `vikunja_push` (`ref: "<extracted_ref>"`, `bucket: "Verify & Document"`, `comment: "Code complete; awaiting verification"`).
   - Remind the user to commit with `[done <extracted_ref>]`.
