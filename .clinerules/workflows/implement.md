# Workflow: /implement

Execute ONE discrete Vikunja child ticket cleanly in Go or HTML/JS.

1. **Pull Ticket & Move to `In Progress`:**
   - Call `pull` on `vikunja` for the ticket ref provided by the user (e.g., `meta#8`).
   - Call `push` on `vikunja` (`ref`, `bucket: "In Progress"`).

2. **Read `Spec:` and `Target File:`:**
   - Read the `Spec:` path and `Target File:` path specified in the ticket description (and `tasks.md` if needed) before making any edits.

3. **Implement Complete Code in Place:**
   - Language: **Go (`*.go`)** for backend/tests or **HTML/JS** for frontend — **NEVER Python (`*.py`)**.
   - Edit the target workspace file (or create `*_test.go` when specified) with complete, working code—no stubs, no `TODO` placeholders, no invented directories.

4. **Check Off Task & Move to `Verify & Document`:**
   - Check off the completed `- [x]` item in `specs/<capability>/tasks.md`.
   - Call `push` on `vikunja` (`ref`, `bucket: "Verify & Document"`).
