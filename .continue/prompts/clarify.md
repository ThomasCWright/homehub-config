---
name: clarify
description: Clarify ambiguities in a canonical feature specification
alwaysApply: false
---
You are running the GitHub Spec Kit `/clarify` workflow. DO NOT write code yet.

User input:
{{{ input }}}

Follow these steps in order:

1. **Inspect Active Spec (Continue Built-in File Tool):**
   - Use the attached `@spec.md` context if provided; otherwise locate `specs/<capability>/spec.md` via `file_glob_search` and read it using `read_file`.

2. **Identify Ambiguities:**
   - Audit `spec.md` against the HomeHub Constitution for missing edge cases, unclear data schemas, SELinux/Caddy constraints, or untestable requirements.

3. **Ask & Overwrite `spec.md`:**
   - Ask up to 5 targeted, numbered questions with recommended defaults to resolve all ambiguities.
   - Once answered, overwrite the entire `specs/<capability>/spec.md` cleanly using `create_new_file` or `edit_existing_file` (passing `filepath: "specs/<capability>/spec.md"` and `contents: "<full markdown>"`) with all clarifications integrated and zero leftover `[NEEDS CLARIFICATION]` markers.
   - **STOP your response immediately after updating `spec.md`.**
