---
name: specify
description: Triage Inbox card into one of the 5 permanent Domain Projects and write spec.md
alwaysApply: false
---
You are running the GitHub Spec Kit `/specify` workflow.
1. Call `vikunja_pull` with `ref: "{{{ input }}}"` (or `vikunja_board` if empty) to inspect the card.
2. **Project Triage Check (Prevent Project Proliferation):**
   - Prefer placing cards into one of the **5 permanent Domain Projects** (`Infra: Core Control Plane`, `Media: Freeview & DVR`, `Compute: Windows Worker`, `AI & Voice: Local Assistant`, `Meta: HomeHub Governance`). Do NOT create new root projects for individual features.
   - If the card is in `Inbox`, call `vikunja_projects`, pick the best-fitting permanent Domain Project, move it via `vikunja_move_project`, and use the returned `<new_project#index>` ref.
   - Only if a card is a massive standalone subsystem that cannot fit any of the 5 Domains, STOP and propose a **nested sub-project name + parent Domain** for user approval before calling `vikunja_create_project` with `parent_project`.
3. Call `speckit_scaffold` with `ref: "<ref>"` and `title: "<exact ticket title>"`.
4. Call `workspace_write` to write a complete feature specification into `SPEC_FILE` (including Overview & Context with `<ref>`, User Scenarios & Testing, Edge Cases, Functional Requirements `FR-001+`, and Success Criteria `SC-001+`), then stop and report `SPEC_FILE`.
