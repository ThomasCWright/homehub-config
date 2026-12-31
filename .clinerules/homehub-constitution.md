# HomeHub Constitution & Cline Execution Rules

- Always read and strictly obey `docs/CONSTITUTION.md` on every task.
- **Anti-Hallucination & Atomic Tickets:** Verify file paths before referencing them; in Go, use only the standard library unless an external module is already in `go.mod`; never write `// TODO` or stub placeholders.
- **In-Place Checklist Updates:** When marking a task complete in `specs/<capability>/tasks.md`, use `replace_in_file` to change `- [ ] **<ref>**` to `- [x] **<ref>**` in place—never append a duplicate line.
