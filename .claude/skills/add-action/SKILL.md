---
name: add-action
description: Add or change something FMOS can run from its menu (a new repair, check, tool, or network action in internal/actions). Use when a task adds a menu action or changes what an action runs.
---

# Add an FMOS action

Read `.claude/docs/architecture.md` (Actions) and `.claude/docs/safety.md`
first.

1. **Pick the existing tool.** FMOS runs a tool that already exists. Find the
   exact program, its trusted full path (System32 on Windows), and the exact
   arguments. Prefer flags that force English output (DISM `/English`) so
   `Findings` work on any Windows language.
2. **Add the struct** to `internal/actions/actions_<os>.go` (Windows first):
   - `ID`: stable, kebab-case (used by `fmos --open <id>`). Never rename it later.
   - `Section`: a menu section ID from `internal/tui/menu.go`.
   - `Name` and `Description`: plain English, how long it takes, whether Esc stops it.
   - `Steps`: one per program, each with a short `Name`, `Program`, `Args`.
   - Flags: `NeedsAdmin`, `ChangesSystem`, `MayNeedRestart`, `NeedsInternet`.
     Be honest; these drive the review screen.
3. **Add Findings** when exit codes do not tell the whole story. List failure
   phrases before success phrases, so a failure is never reported as success.
   Set `AllGood` and `NotAllGood`. Base phrases on real captured output, not
   guesses; if you have none, say so and ask the user to capture it.
4. **System-changing?** It goes through the review screen (Y), cannot be
   stopped, and refuses to run without logs. Explain every risk in the
   `Description`. Never add anything from the "Never automatic" list without
   asking the user first.
5. **Other systems:** if the action has no equivalent there, do not invent
   one. The section must say "Not available on ... yet".
6. **Docs:** add a row to the README's "What FMOS can do" table (see
   `.claude/docs/writing.md`; keep the README short), and note in the `todo.md` step what was
   built and what is left to verify.
7. **Check:** run the `check` skill, then test it on the machine as
   `.claude/docs/testing.md` describes (ask before anything that installs,
   downloads, or changes the system). Then tell the user exactly what to
   verify on a real Windows machine; do not check off the todo item yourself.
