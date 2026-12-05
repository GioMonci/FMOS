---
name: check
description: Format-check, vet, and cross-compile FMOS for every supported system. Use before committing and after any Go change.
---

# Check FMOS builds

Run from the repository root. All of it must pass before a commit.

1. `gofmt -l .` must print nothing. If it lists files, run `gofmt -w` on
   those files only, and mention it.
2. `go vet ./...`
3. Cross-compile every system, so OS-specific files that the current machine
   skips are still checked:

   ```bash
   for target in windows/amd64 windows/arm64 darwin/arm64 linux/amd64; do
     CGO_ENABLED=0 GOOS=${target%/*} GOARCH=${target#*/} go vet ./... || exit 1
     CGO_ENABLED=0 GOOS=${target%/*} GOARCH=${target#*/} go build -o /dev/null ./cmd/fmos || exit 1
   done
   ```

   In PowerShell, set `$env:CGO_ENABLED`, `$env:GOOS`, and `$env:GOARCH` for
   each target instead, and remove them afterwards.

Report each result. If something fails, show the error and fix the cause; do
not silence `go vet`.

Compiling is not verifying. Behavior on a real machine is checked by the user
(see `todo.md`); say what still needs that.
