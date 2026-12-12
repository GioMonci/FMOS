# AGENTS.md

FMOS (Fix My OS) is a Go terminal app that gathers common OS repair and
troubleshooting tools into one beginner-friendly menu. It runs tools that
already exist (`sfc`, DISM, winget, Defender), explains results in plain
English, and logs everything. Most users are not technical. Windows first;
macOS and Debian-based Linux later.

## Always

- Safety first. Nothing destructive runs automatically; system-changing
  actions need the review screen and **Y**.
- Run programs only through `internal/runner`: full path, separate
  arguments, no shell strings.
- OS-specific code only in `_windows.go`, `_darwin.go`, `_linux.go`, or
  `_other.go` files.
- Simple, boring Go. Pure Go, no new dependencies without a reason.
- Before finishing: `gofmt -l .` prints nothing and `go vet ./...` passes.
- Work in `todo.md` order. Only the user marks a step verified; finished
  steps move to `done.md`.

## Read when relevant

- [Architecture](.claude/docs/architecture.md): packages, actions, logs
- [Safety](.claude/docs/safety.md): commands, admin, risky actions
- [Code style](.claude/docs/code-style.md): Go, platforms, dependencies
- [Writing](.claude/docs/writing.md): screen text, errors, docs
- [Releases](.claude/docs/releases.md): builds, file names, updates
- [Testing](.claude/docs/testing.md): testing before handing a step over, and what to ask first
- [Revealing information](.claude/docs/revealing-info.md): what never goes in repo files

## Workflows

Claude Code loads these as skills; other tools can follow them as checklists:
[add-action](.claude/skills/add-action/SKILL.md),
[check](.claude/skills/check/SKILL.md),
[finish-step](.claude/skills/finish-step/SKILL.md),
[release](.claude/skills/release/SKILL.md).
