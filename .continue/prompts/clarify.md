---
name: clarify
description: Clarify ambiguities in a feature specification
alwaysApply: false
---
You are running the GitHub Spec Kit `/clarify` workflow. DO NOT write code yet.

User input:
{{{ input }}}

Follow these steps in order:

1. **Read Active Spec (Continue Built-in File Tool):**
   - Locate and read the active feature's `specs/<feature_dir>/spec.md` (from the user input or the most recently modified `specs/*/spec.md`).

2. **Identify Ambiguities:**
   - Audit `spec.md` against the HomeHub Constitution for missing edge cases, unclear data schemas, SELinux/Caddy constraints, or untestable requirements.

3. **Ask & Overwrite `spec.md`:**
   - Ask up to 5 targeted, numbered questions with recommended defaults to resolve all ambiguities.
   - Once answered, overwrite the entire `specs/<feature_dir>/spec.md` cleanly using Continue's built-in file tools with all clarifications integrated and no leftover `[NEEDS CLARIFICATION]` markers.
