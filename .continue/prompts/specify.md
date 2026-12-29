---
name: specify
description: Triage a Vikunja card into a project and write spec.md using Continue's built-in file tools
alwaysApply: false
---
User input:
{{{ input }}}

Follow these steps in order:

1. **Pull Ticket & Check Lineage (Vikunja MCP):**
   - Extract the target Vikunja ticket ref (e.g. `backlog#7`), any referenced **original/completed ticket ref** (e.g. `dialysis#2`), and any extra user notes from the user input above.
   - Call `vikunja_pull` on the target ticket.
   - If this card is a refinement or follow-up to an earlier ticket, also call `vikunja_pull` on the original ticket, read its existing `specs/*/spec.md` (if present) for baseline context, and call `vikunja_relate` (`ref`, `other_ref`, `kind: "related"`) to link them in Vikunja.


2. **Project Triage Check (Vikunja MCP):**
   - If the card is currently in `Inbox`, call `vikunja_projects` (`filter: ""`) to inspect existing projects.
   - Match the card to the best-fitting existing project (ignoring `Inbox`).
   - **If a good fit exists:** Call `vikunja_move_project` (`ref: "<current_ref>"`, `project: "<exact_project_title>"`), and use the returned `<new_project#index>` ref for all subsequent steps.
   - **If no existing project fits:** STOP and propose a new project name (and optional parent project to nest under) for user approval before calling `vikunja_create_project`.

3. **Completeness Check (Clarify Before Writing):**
   - Combine the Vikunja card description with any **Additional Requirements & Context**.
   - If critical details needed to write concrete Functional Requirements or Success Criteria are missing or ambiguous, **STOP before creating `spec.md`**. Ask 2–4 concise, numbered questions with sensible defaults and wait for the user's reply.

4. **Write `spec.md` (Continue Built-in File Tool):**
   - Create `specs/<slugified-ref>-<slugified-title>/spec.md` using Continue's built-in `create_new_file` tool (e.g., `specs/meta-3-dialysis-timer/spec.md`).
   - Include:
     - Overview & Context (explicitly recording the `<ref>` and target source files)
     - User Scenarios & Testing
     - Edge Cases
     - Functional Requirements (`FR-001+`)
     - Success Criteria (`SC-001+`)
   - Stop after creating `spec.md` and report the file path.
