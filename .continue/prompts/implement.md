---
name: implement
description: Execute ONE discrete Vikunja child ticket cleanly without stubs
alwaysApply: false
---
You are running the GitHub Spec Kit `/implement` workflow for a SINGLE discrete ticket: {{{ input }}}
1. Run `/opt/homehub/vikunja-sync pull {{{ input }}}` via terminal to read that single ticket's exact scope and verify it is in `Ready` or `In Progress`.
2. Move ONLY that ticket to `In Progress`: `/opt/homehub/vikunja-sync push {{{ input }}} "In Progress" "Started implementation"`.
3. Read `.specify/memory/constitution.md` and only the specific target file(s) mentioned in the ticket.
4. Implement the complete, working code for that single ticket (NO stubs, NO `TODO` placeholders, NO unverified imports).
5. Move the ticket to `Verify & Document`: `/opt/homehub/vikunja-sync push {{{ input }}} "Verify & Document" "Code complete; awaiting verification"`, check off its line in `specs/*/tasks.md`, and remind the user to commit with `[done {{{ input }}}]`.
