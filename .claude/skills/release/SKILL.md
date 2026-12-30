---
name: release
description: Build an FMOS release with the release script and prepare it for GitHub.
disable-model-invocation: true
argument-hint: "[version, such as 0.1.3]"
---

# Make an FMOS release

Follow `CONTRIBUTING.md` (Making a release) and `.claude/docs/releases.md`.
Version: $ARGUMENTS.

1. Confirm the version is higher than the latest release
   (`git ls-remote --tags origin`; `gh` may not be installed) and that
   `git status` is clean and pushed. Stop and ask if not.
2. Run the `check` skill.
3. Run `powershell -ExecutionPolicy Bypass -File scripts\release.ps1 <version>`
   on Windows, or `scripts/release.sh <version>` elsewhere. If the script
   stops, report why; never work around its checks.
4. Check that no personal information got into the release programs, so
   the script's `-trimpath` really worked. In Bash (Git Bash on Windows),
   search every `fmos-*` program for this computer's own values, read at run
   time so they are never written into a repo file:

   ```bash
   dir=build/release/v<version>
   name="${USERNAME:-$USER}"
   for value in "$HOME" "$(cygpath -w "$HOME" 2>/dev/null)" "$(cygpath -m "$HOME" 2>/dev/null)" \
       "$(pwd)" "$(cygpath -w "$(pwd)" 2>/dev/null)" "$(cygpath -m "$(pwd)" 2>/dev/null)" \
       "$(git config user.email)" "${COMPUTERNAME:-$(hostname)}" \
       "Users/$name" "Users\\$name" "home/$name"; do
     [ -z "$value" ] && continue
     for file in "$dir"/fmos-*; do
       hits=$(grep -a -F -i -c -- "$value" "$file")
       [ "$hits" != 0 ] && echo "FOUND in $(basename "$file"): a personal value ($hits lines)"
     done
   done
   ```

   It must print nothing. If it finds anything, stop: do not hand over the
   release, and tell the user which file and which kind of value (path, email,
   computer name) without printing the value itself. The GitHub account name
   in the module path (`github.com/GioMonci/FMOS`) is expected and public.
   To confirm the search works, the same loop over `build/dev/fmos-x64.exe`
   (built without `-trimpath`) should find the repo path.
5. Draft `build/release/v<version>/notes.md`: short plain English from the
   commits since the last tag (`git log v<last>..HEAD`). FMOS's Updates
   screen links to the release page, but copies up to 0.1.4 print the notes
   on screen, so keep them to a few short lines. Show it to the user.
6. **Never publish.** The user always publishes releases themselves. Hand
   over: the tag (`v<version>` on the commit the script named), the title
   (`FMOS <version>`), the notes, and the files to attach from
   `build/release/v<version>/`: the programs and `SHA256SUMS.txt`, never
   `notes.md`, never anything from `build/dev/`. A full release, not a
   pre-release.
7. Once the user says it is published, set `version` in `cmd/fmos/main.go`
   to the next `-dev` version, rebuild the Windows file details for it ("Icon
   and file details" in `.claude/docs/releases.md`), and offer to commit both.
8. Remind the user to check a development build's Updates screen offers it.
