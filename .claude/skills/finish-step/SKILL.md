---
name: finish-step
description: Move a verified todo.md step into done.md with a short summary. Use only when the user says a step has been verified on a real machine.
disable-model-invocation: true
argument-hint: "[step number]"
---

# Finish a todo step

Only the user can say a step is verified. Do not run this on your own.

1. Read step $ARGUMENTS in `todo.md`. If any of its checklist items are not
   checked, list them and ask the user whether they were verified.
2. Add it to `done.md` under its phase, keeping the same step number, in this
   shape (2 to 4 lines):

   ```markdown
   ### 13. Fix Windows files
   What was built, in one or two sentences. How it was verified, on what, and when (date).
   ```

3. Lasting decisions and their reasons (rules, not history) go into the
   matching `.claude/docs/` file, not into `done.md`.
4. Delete the step from `todo.md`. Keep the other step numbers as they are,
   because code and docs refer to them.
5. If anything still open was found along the way, add it to `todo.md`.
