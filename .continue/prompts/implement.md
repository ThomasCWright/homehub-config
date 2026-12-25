---
name: implement
description: Execute ONE discrete Vikunja child ticket via MCP cleanly without stubs
alwaysApply: false
---
You are running the GitHub Spec Kit `/implement` workflow for a SINGLE discrete ticket: {{{ input }}}. Use ONLY the `HomeHub Vikunja & SpecKit` MCP tools (`vikunja_pull`, `vikunja_push`, `workspace_read`, `workspace_write`).
1. Call `vikunja_pull` with `ref: "{{{ input }}}"` to inspect that single ticket's exact scope.
2. Call `vikunja_push` (`ref: "{{{ input }}}"`, `bucket: "In Progress"`, `comment: "Started implementation"`).
3. Call `workspace_read` on `.specify/memory/constitution.md` and the specific target file(s) mentioned in the ticket.
4. Call `workspace_write` to implement the complete, working code for that single ticket (NO stubs, NO `TODO` placeholders, NO unverified imports).
5. Call `vikunja_push` (`ref: "{{{ input }}}"`, `bucket: "Verify & Document"`, `comment: "Code complete; awaiting verification"`), update `specs/00X-.../tasks.md`, and remind the user to commit with `[done {{{ input }}}]`.
