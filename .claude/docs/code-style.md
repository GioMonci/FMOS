# Code style

Readable, boring, dependable Go. Prefer clear step-by-step logic over clever
abstractions.

## Go

- Go 1.27 or newer, one module: `github.com/GioMonci/FMOS`.
- Formatted with `gofmt`, clean under `go vet`.
- Small files, small packages, small functions with one purpose.
- Clear names, no obscure abbreviations. Comment the why, in plain English.
- Return errors with context: `fmt.Errorf("running sfc: %w", err)`.
- `defer` for cleanup.
- Minimal global state. No hidden side effects.

Avoid: giant files, ignored errors (`_ = err`), silent failures, `panic` for
normal errors, interfaces before a second implementation exists, goroutines
without an owner and a way to stop, and hardcoded machine paths, usernames, or
drive letters.

## Platforms

- **Windows first.** Build and verify on Windows before porting.
- "Linux" means Debian-based (apt and dpkg; check `ID` and `ID_LIKE` in
  `/etc/os-release`). Do not assume `ubuntu-drivers`, snap, or NetworkManager
  exist on plain Debian.
- OS-specific code goes only in `_windows.go`, `_darwin.go`, `_linux.go`, or
  `_other.go` (starts with `//go:build !windows`) files. The TUI, logging, and
  runner stay free of OS-specific commands and paths.
- Each OS has its own action list. A section with nothing available says so
  ("Not available on macOS yet") instead of disappearing.

## Dependencies

- Bubble Tea v2 (`charm.land/bubbletea/v2`) and Lip Gloss v2
  (`charm.land/lipgloss/v2`). Never the old `github.com/charmbracelet/...` v1
  paths; v2's API is different.
- Bubbles v2 only when a component is clearly simpler than a few lines of our own.
- `golang.org/x/sys` for Windows APIs.
- Standard library first. Pure Go (`CGO_ENABLED=0`) so cross-compiling stays
  easy. Do not add dependencies, build tools, test frameworks, CI, or config
  files unless a feature needs them, and explain why.

## Checking your work

```powershell
gofmt -l .        # must print nothing
go vet ./...
go build ./...
```

Also cross-compile for the other systems (the `check` skill does all of this).
Run without building: `go run ./cmd/fmos`. Development builds go in
`build/dev/` (commands in `CONTRIBUTING.md`).

Tests and GitHub Actions are deferred on purpose. When tests come, they go
next to the code as `_test.go` files. No `tests/` folder unless asked.

## Changes and commits

- Keep changes focused. Do not mix unrelated changes, reformat whole files,
  rename files, or change public APIs without a clear reason.
- Preserve existing behavior unless the task says otherwise.
- Do not delete files or rename major folders without a reason.
- Never commit logs, build output, or private config (use `*.example` files).
- Generated files go in `build/` or the logs folder, never in source folders.
- `docs/` holds only the website. Project documentation goes in `README.md`.
