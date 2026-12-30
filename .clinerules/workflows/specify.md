# Workflow: /specify

Triage a Vikunja card, check lineage/overlaps, and create or update a canonical `spec.md`.

1. **Pull Ticket & Scan Lineage / Overlaps (`vikunja` MCP):**
   - Call `pull` on the target Vikunja ticket ref from the user's message (e.g., `inbox#9`).
   - Call `search` with the feature's core domain keyword to find completed baseline tickets (`Done`) and overlapping `Backlog`/`Ready` cards.
   - If this ticket refines an earlier completed ticket, call `relate` (`ref`, `other_ref`, `kind: "related"`).

2. **Project Triage (`vikunja` MCP):**
   - If the card is in `Inbox`, call `projects` and move it to the best-fitting existing project via `move_project`, using the returned `<project#index>` ref going forward.
   - If no existing project fits, **STOP** and propose a new project name for approval before calling `create_project`.

3. **Clarify Before Writing:**
   - If critical requirements or existing workspace file paths are unclear—or if overlapping backlog cards were found—**STOP** and ask 2–4 concise, numbered questions with recommended defaults.

4. **Create or Update Canonical `spec.md`:**
   - Use a permanent capability folder (`specs/<capability>/spec.md`)—never include Vikunja project names or ticket IDs in the folder name.
   - If `specs/<capability>/spec.md` already exists, update it in place and append the new `<ref>` to its `vikunja_refs` YAML frontmatter.
   - Otherwise, write `specs/<capability>/spec.md` with YAML frontmatter (`feature`, `status: active`, `vikunja_refs`), Overview & Context (including Existing Workspace Files), User Scenarios, Functional Requirements (`FR-001+`), Edge Cases (`EC-001+`), and Success Criteria (`SC-001+`).
