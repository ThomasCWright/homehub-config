---
name: specify
description: Triage a Vikunja card, check lineage/overlaps, and update or create canonical spec.md
alwaysApply: false
---
User input:
{{{ input }}}

Follow these steps in order:

1. **Pull Ticket & Scan Lineage / Overlaps (Vikunja MCP):**
   - Extract the target Vikunja ticket ref (e.g., `inbox#9`), any referenced original ticket ref, and any **Additional Requirements & Context** from the user input above.
   - Call `vikunja_pull` on the target ticket.
   - Call `vikunja_search` with the core domain keyword (e.g., `"dialysis"`) to find completed baseline tickets (`Done`) and overlapping `Backlog`/`Ready` cards.
   - If this card refines an earlier ticket, call `vikunja_relate` (`ref`, `other_ref`, `kind: "related"`) to link them in Vikunja.

2. **Project Triage Check (Vikunja MCP):**
   - If the card is in `Inbox`, call `vikunja_projects` (`filter: ""`) and move it to the best-fitting existing project via `vikunja_move_project` (`ref`, `project`), using the returned `<new_project#index>` ref going forward.
   - If no existing project fits, **STOP** and propose a new project name (and optional parent project) for approval before calling `vikunja_create_project`.

3. **Completeness & Scope Check (Clarify Before Writing):**
   - Combine the Vikunja ticket description, any sibling/baseline findings from Step 1, and any **Additional Requirements & Context**.
   - If critical requirements are missing—or if overlapping backlog cards were found and it is unclear whether to absorb or defer them—**STOP** and ask 2–4 concise, numbered questions with recommended defaults.

4. **Create or Update Canonical `spec.md` (Continue Built-in File Tool):**
   - Use a **permanent capability folder** (`specs/<capability>/spec.md`, e.g., `specs/dialysis-timer/spec.md`)—never include Vikunja project names or ticket IDs in the folder name.
   - Use `file_glob_search` (`specs/*`) to check if `specs/<capability>/spec.md` already exists. If it does, read it and overwrite it cleanly with the new `<ref>` added to its `vikunja_refs` YAML frontmatter.
   - Otherwise, use `create_new_file` (passing `filepath: "specs/<capability>/spec.md"` and `contents: "<full markdown>"`) with YAML frontmatter (`feature`, `status: active`, `vikunja_refs: ["<ref>"]`), Overview & Context, User Scenarios, Edge Cases, Functional Requirements (`FR-001+`), and Success Criteria (`SC-001+`).
   - **STOP your response immediately after saving `spec.md`**—do not chain another tool call in the same turn.
