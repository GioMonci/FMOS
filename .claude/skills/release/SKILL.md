---
name: release
description: Build an FMOS release with the release script and prepare it for GitHub.
disable-model-invocation: true
argument-hint: "[version, such as 0.1.3]"
---

# Make an FMOS release

Follow `CONTRIBUTING.md` (Making a release) and `.claude/docs/releases.md`.
Version: $ARGUMENTS.

1. Confirm the version is higher than the latest release (`gh release list`)
   and that `git status` is clean and pushed. Stop and ask if not.
2. Run the `check` skill.
3. Run `powershell -ExecutionPolicy Bypass -File scripts\release.ps1 <version>`
   on Windows, or `scripts/release.sh <version>` elsewhere. If the script
   stops, report why; never work around its checks.
4. Draft `build/release/v<version>/notes.md`: short plain English from the
   commits since the last tag (`git log v<last>..HEAD`). FMOS shows it on the
   Updates screen. Show it to the user.
5. **Ask before publishing.** Publishing is public and every FMOS copy will
   offer it. Only after a yes, run the `gh release create` command the
   script printed: a full release (not a pre-release) with the programs and
   `SHA256SUMS.txt`, never `notes.md`, never anything from `build/dev/`.
6. Set `version` in `cmd/fmos/main.go` to the next `-dev` version and offer to
   commit it.
7. Remind the user to check a development build's Updates screen offers it.
