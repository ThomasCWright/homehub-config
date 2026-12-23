---
name: specify
description: Write a detailed, clean Spec Kit feature specification into spec.md
alwaysApply: false
---
You are running the GitHub Spec Kit `/specify` workflow. DO NOT write application code or edit `docs/` yet.
1. Read `.specify/templates/spec-template.md` and `.specify/memory/constitution.md`.
2. Write a thorough, complete feature specification directly into the target `spec.md` using `create_new_file`.
3. You MUST include all sections from `.specify/templates/spec-template.md`:
   - **Overview & Context**
   - **User Scenarios & Testing** (detailed User Stories with Given/When/Then Acceptance Scenarios)
   - **Edge Cases & Error Handling**
   - **Functional Requirements** (`FR-001`, `FR-002`, etc.)
   - **Success Criteria** (`SC-001`, `SC-002`, etc.)
4. Stop immediately after writing `spec.md` and report the file path.
