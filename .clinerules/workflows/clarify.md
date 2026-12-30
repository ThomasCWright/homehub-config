# Workflow: /clarify

Clarify ambiguities in an active `spec.md` without writing application code.

1. **Read Active `spec.md`:**
   - Read the `spec.md` path provided by the user (or locate `specs/**/spec.md` via `list_files`).

2. **Identify Ambiguities:**
   - Audit `spec.md` against `.clinerules/homehub-constitution.md` for missing edge cases, unclear schemas, SELinux/Caddy constraints, or untestable requirements.

3. **Ask & Update `spec.md`:**
   - Ask up to 5 targeted, numbered questions with recommended defaults.
   - Once answered, update `specs/<capability>/spec.md` cleanly with all clarifications integrated and zero leftover `[NEEDS CLARIFICATION]` markers.
