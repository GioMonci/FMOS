# FMOS To-Do

FMOS (Fix My OS) is a Go terminal app (TUI) that puts common OS repair,
maintenance, and troubleshooting tools in one place. A lot of useful options are
hidden in settings pages, built-in admin tools, or separate apps. FMOS gathers
them into one simple menu.

**We are not reinventing the wheel.** FMOS runs tools that already exist,
shows their results clearly, logs what happened, and explains it in plain
English. Fancier features can come later.

**Windows first.** Every feature is built and verified on Windows before it is
ported. macOS and Debian-based Linux come after that, for features that make sense there.

Work through the phases in order. Check off an item only when its behavior has
been verified on a real machine or VM. Follow the rules in `AGENTS.md`.

## Decisions

- **Who it's for:** me, my friends, and people whose PCs I build. Most of them
  are not technical. FMOS should let them fix common problems, or collect logs
  to send me, without me being there in person.
- **Language:** Go. Replaces the old C++ foundation and the earlier C#/.NET plan.
- **TUI:** Bubble Tea v2 and Lip Gloss v2 from Charm (`charm.land/...`).
- **Layout:** system info panel on the left, menu on the right.
- **Menu sections:** OS Repair, Tools, Network, Logs, Updates.
- **Platforms:** Windows (main), then macOS and Debian-based Linux (Debian,
  Ubuntu, Linux Mint, Pop!_OS, and others that use apt and dpkg).
- **System info:** on Windows, one read-only PowerShell query of built-in
  Windows data, because fastfetch is usually not installed there. On macOS and
  Linux, `fastfetch --format json`, parsed into FMOS's own panel.
- **Distribution:** a single portable program per computer on GitHub Releases
  (`fmos-x64.exe`, `fmos-arm64.exe`, and `fmos-macos` for my own Mac). No installer.
- **Updates:** FMOS checks GitHub for a newer release and updates itself only
  after the user confirms.
- **Website:** plain HTML/CSS on GitHub Pages, served from `docs/`: a short
  download page and a help page. One small script picks the download for the
  visitor's computer.
- **Logs:** the user's own app-data folder (`%LOCALAPPDATA%\FMOS\logs` on
  Windows), wherever the FMOS program is, even Downloads. It is always
  writable, not synced to OneDrive, and keeps every log in one place across
  updates. People reach it through Logs > Open logs folder.

```text
┌─ System ─────────────────────────┐ ┌─ Menu ───────────┐
│ OS:     Windows 11 Pro 24H2      │ │ > OS Repair      │
│ CPU:    ...                      │ │   Tools          │
│ GPU:    ...                      │ │   Network        │
│ RAM:    12.1 GB / 32 GB          │ │   Logs           │
│ Disk:   C: 210 GB free of 931 GB │ │   Updates        │
│ Admin:  Yes                      │ │   Quit           │
└──────────────────────────────────┘ └──────────────────┘
 ↑/↓ move   Enter select   Esc back   q quit
```

## Open questions

- [ ] Code signing: unsigned downloads trigger a Windows SmartScreen warning.
  That's acceptable for friends at first, because the install guide explains
  it. Decide later whether paid signing is worth it. Windows 11 computers
  with Smart App Control turned on block unsigned programs completely, with no
  "Run anyway" button, so FMOS cannot run on them until it is signed.
- [ ] Release signing (deferred for now): sign each release with a private key
  kept off GitHub, and have FMOS refuse updates without a valid signature
  (`crypto/ed25519`, no new dependency). Without it, someone who got into the
  GitHub account could publish a harmful update with a matching checksum.
  Until then, the GitHub account must have two-factor login turned on. Copies
  already handed out only gain this protection once they update to a version
  that checks signatures.

## Phase 1: Go foundation and TUI

### 1. [x] Replace the C++ foundation with Go

Verified on macOS and Windows.

- Remove `src/main.cpp` and `CMakeLists.txt`.
- Add `go.mod` and `cmd/fmos/main.go`.
- `fmos --help` and `fmos --version` work without opening the TUI.
- Update `.gitignore` for Go output (keep `build/` ignored).
- Update `README.md`, `CONTRIBUTING.md`, and the "Current state" and folder
  sections of `AGENTS.md` to match.
- Verify it builds and runs on Windows 10 and 11 (x64), and cross-compiles from macOS.

### 2. [x] Build the TUI skeleton

Verified on macOS and Windows, including double-clicking `fmos-x64.exe`.

- Bubble Tea app with the system panel on the left and the menu on the right.
- Menu: OS Repair, Tools, Network, Logs, Quit.
- Keyboard navigation with key hints at the bottom: arrows or `j`/`k`, Enter, Esc, `q`.
- Sections without features yet say "Coming soon" instead of being hidden.
- Stack the panels vertically when the terminal is too narrow.
- Stay readable in Windows Terminal and the older console window. Do not rely
  on color alone to show meaning.
- Double-clicking `fmos.exe` opens the menu, and the window stays open until
  the user quits.

### 3. [x] Add the system info panel

Verified on macOS, both with and without fastfetch, and on Windows with the
built-in Windows query.

- Show OS and version, CPU, GPU, RAM used/total, disk space, uptime, current
  user, and whether FMOS is running as admin.
- On Windows, use one read-only PowerShell query. On macOS and Linux, use
  `fastfetch --format json`, and explain how to install it when it is missing.
- Load the details in the background so the menu opens right away.
- If a value cannot be read, show "Unknown" and explain why. Never crash the panel.
- Keep this panel read-only.

### 4. [x] Add session logging

Verified on macOS: logs land in `~/Library/Logs/FMOS`, the warning appears when
the folder cannot be created, two sessions in the same second get separate
files, quitting early is noted, and "Open logs folder" opens Finder. Verified
on Windows: logs land in `%LOCALAPPDATA%\FMOS\logs`, and "Open logs folder"
opens File Explorer.

- Create a timestamped session log (`fmos-YYYY-MM-DD_HH-MM-SS.txt`) in the
  user's app-data folder: `%LOCALAPPDATA%\FMOS\logs` on Windows,
  `~/Library/Logs/FMOS` on macOS, `~/.local/state/fmos/logs` on Linux.
- Show the log's full path in the Logs section and after quitting, with an
  "Open logs folder" button (File Explorer, Finder, or `xdg-open`).
- At the start of each session, log the date and time, FMOS version, and the
  System panel details (including OS and admin status) with their `Problems`.
- Check that logs can be saved when FMOS starts. If not, keep running, show a
  warning, and suggest checking disk space and reopening FMOS.
- End each session with a short summary: when it ended, how long it ran, and
  what was run.
- Generated logs stay out of Git.

### 5. [x] Add the command runner

Verified on macOS with Network > Show network details (`ifconfig`), plus test
runs of every outcome. Verified on Windows with `ipconfig /all`.

- Run known programs by full path with explicit arguments through `os/exec`
  (`internal/runner`). Never build shell command strings or search PATH.
- Show output live on a full-width task screen with the elapsed time. No fake
  percentage progress. After it finishes, the output can be scrolled.
- Report each outcome clearly: finished, failed (with exit code), program not
  found, could not start, or stopped.
- Log each action: the exact command, admin status, start time, duration, exit
  code, outcome, errors, and full output. The end-of-session summary lists
  every action and how it ended.
- Refuse to run system-changing actions when logs cannot be saved.
- Actions are listed in `internal/actions` (one file per OS). The first one is
  Network > Show network details, which is read-only.

**Stopping (decided):** read-only actions can be stopped with Esc.
System-changing actions cannot be stopped from FMOS, so a repair is never cut
off halfway. FMOS cannot quit while an action runs, so every action finishes
and is logged. On Windows, programs run in their own hidden console, so
closing FMOS's window or pressing Ctrl+C does not interrupt them.

**Left for later steps:**

- "Restart recommended" and "unclear result" depend on reading each tool's
  output, so they are added with each repair (steps 12-15).
- Windows tools print in the console's code page, so non-English characters
  may look wrong. SFC prints UTF-16 when its output is captured. Decode both
  properly when adding SFC (step 14).

### 6. [x] Add admin detection and the action review screen

Verified on macOS with stand-in actions: the review screen, Y to confirm
(Enter does nothing there), refusal without logs, the restart reminder, and
`--open`. The real Windows Administrator restart was verified on Windows 11
in step 12 (2026-11-27): choosing "No" keeps FMOS running, and choosing
"Yes" reopens FMOS as Administrator on the same review screen.

- Code: the review screen is in `internal/tui/review.go`. Restarting as
  Administrator is in `internal/platform/elevate_windows.go`. Each action has a
  stable `ID` used by `fmos --open <id>`.
- The review screen appears for system-changing actions, and for actions that
  need Administrator rights FMOS does not have. Read-only actions that need
  nothing special still run right away.
- Admin detection already exists (`platform.IsAdmin`, added in step 3).
- Describe each action with its name, plain-English explanation, exact command,
  admin requirement, whether it changes the system, whether a restart may be
  needed, and whether it needs internet.
- Before any system-changing action, show that description and ask for confirmation.
- Never restart the computer automatically.

**Getting Administrator rights on Windows (decided):**

- Windows cannot raise a running program to Administrator, because admin
  rights are fixed when a program starts. FMOS can only start a new copy of
  itself as Administrator.
- When an action needs admin and FMOS does not have it, explain why and offer
  **"Restart FMOS as Administrator"**. Choosing it shows the normal Windows
  "Yes/No" (UAC) prompt, opens a new FMOS as Administrator, and closes the old
  window. Use `ShellExecute` with the `runas` verb from `golang.org/x/sys/windows`.
- The new FMOS opens where the user was. The old one passes the action's ID at
  startup (for example `--open dism-checkhealth`), and the new one opens
  straight on that action's review screen. It never runs the action
  automatically, so the user still confirms. Only the action carries over;
  anything else simply starts fresh.
- If the user picks "No" on the prompt (Windows error 1223, "cancelled"), keep
  running without admin, say what will not work, and never ask again on its own.
- On a standard (non-admin) Windows account, the Administrator copy runs as the
  admin account, so its log goes to that account's `%LOCALAPPDATA%` folder.
  **Decided: not passing the log folder along.** An Administrator program
  should not trust a folder path handed to it by a normal program. Most home
  users have admin accounts, where both copies share one logs folder anyway.
- **Not chosen: always starting as Administrator** (a `requireAdministrator`
  manifest). Most features do not need admin. A prompt on every launch teaches
  people to click "Yes" without reading. On a standard user account, the
  Administrator copy runs as the admin account instead of the person's own
  account, which is the wrong user for browser settings and their apps.
- App installs do not need an Administrator FMOS. winget shows the Yes/No
  prompt itself when an installer needs it.
- FMOS is not code-signed, so the prompt says "Unknown publisher" (yellow).
  Explain this in the install guide (step 9).
- macOS and Linux do not relaunch. They run single root-only commands through
  `sudo`, with the terminal handed over to the user (`tea.ExecProcess`).

## Phase 2: First release for friends

Set up downloading, installing, and updating early, while FMOS is still
harmless (menu, system info, logs). It is much easier to test downloads,
SmartScreen warnings, and updates with friends before any repair features exist.

### 7. [x] Add update checking and self-update

Verified on macOS and Windows. The check against the real GitHub works: with
no release yet, it says "This is the newest version". Download, checksum,
swap, and cleanup were tested on macOS against a stand-in GitHub server,
including a tampered download, which was rejected. A real update from the
v0.1.1 release works on macOS and Windows, including the swap and cleanup.

- Code: `internal/update` (check, download, verify, swap, clean up) and the
  Updates section in the menu (`internal/tui/updates.go`).
- FMOS cannot quit while an update installs, so the program file is never left
  half-replaced. The previous version is kept as `<program>.old` until FMOS
  next starts.
- Updates are only downloaded from
  `https://github.com/GioMonci/FMOS/releases/download/`. A release whose links
  point anywhere else is refused.
- Builds whose version ends in `-dev` see the matching release as newer
  (`0.1.0-dev` < `0.1.0`). That is expected for builds made from source.

- This must be in the very first version you share. A copy without it never
  finds out that a new version exists.
- When FMOS starts, check GitHub's latest release in the background
  (`https://api.github.com/repos/GioMonci/FMOS/releases/latest`), and never
  block the menu while checking. Also add a "Check for updates" menu item.
- If a newer version exists, show its version number and release notes, and
  ask before updating. Never update automatically.
- To update:
  1. Download the new exe next to the current one.
  2. Check its SHA-256 against the checksum file in the release.
  3. Rename the running `fmos.exe` out of the way, then move the new one into place.
  4. Ask the user to restart FMOS.
  5. Delete the old copy the next time FMOS starts.
- If GitHub cannot be reached, show "Could not check for updates" and carry on normally.
- Log every check and every update. Use only the standard library (`net/http`,
  `crypto/sha256`).

### 8. [x] Set up the release process and publish the first release

**Published v0.1.1** (the first release) on GitHub: tag `v0.1.1` on commit
`353dfe0`, with `fmos-x64.exe`, `fmos-arm64.exe`, `fmos-macos`, and
`SHA256SUMS.txt`. Checked after publishing:

- The files on GitHub are identical to the checked local files, and match
  their fingerprints.
- A real update from GitHub works on macOS and Windows: older copies updated
  themselves to 0.1.1, and the `.old` copy was cleaned up on the next start.

- `scripts/release.ps1` is the Windows version, with the same steps and checks.
  It works: v0.1.2 was built with it on Windows (2026-11-27). The files on
  GitHub match the local build's fingerprints, and a scan of all three programs (2026-12-01).
- `scripts/release.sh 0.1.0` builds `fmos-x64.exe`, `fmos-arm64.exe`, and
  `fmos-macos` into `build/release/v0.1.0/` with `-trimpath` and
  `-ldflags "-X main.version=0.1.0"`, then writes `SHA256SUMS.txt` and a
  `notes.md` template. It refuses uncommitted changes, existing tags, and
  existing release folders.
- The script checks its own work: no folder paths from this computer inside the
  files (it stops if `-trimpath` is missing), the fingerprints match, and the
  Mac build reports the right version. Tested in a throwaway copy of the repo,
  including a deliberately broken script without `-trimpath`, which it caught.
  The updater installed the real `fmos-macos` from those files and reported
  "FMOS 0.1.0".
- Development builds go in `build/dev/`. Release builds keep the same file names,
  because the updater and download links need exact names. The folder, the
  `--version` output, and the fingerprints tell them apart.
- The full steps are in `CONTRIBUTING.md` (Making a release): commit and push,
  run the script, write notes, publish with `gh release create` or on
  github.com, then check that a development build's Updates screen offers it.
- Publish v0.1.0 as a full release (not a pre-release), with the three programs
  and `SHA256SUMS.txt` (not `notes.md`).

### 9. [x] Write the install guide in the README

**Written** in the README's Getting FMOS section. The three download links
work (checked against the v0.1.1 release). Checked on Windows with a fresh
download from the website: SmartScreen's warning appears and "Run anyway"
works. A copy from a flash drive shows no warning, because only downloaded
files carry the "from the internet" mark. On a second Windows PC (2026-10-26),
the downloaded file opened with no SmartScreen warning at all, so the guide
says the warning "may" appear. Screenshots were skipped on purpose (see Later
ideas): a friend got through from the written steps alone.

- Write it for people who are not technical.
- Cover these points:
  - Which file to download (`fmos-x64.exe` or `fmos-arm64.exe`). Settings >
    System > About shows "x64-based processor" or "ARM-based processor".
  - Where to keep the file: anywhere they own, such as Downloads or the
    Desktop. Not `C:\Program Files`, where FMOS cannot update itself.
  - The browser download warning, and SmartScreen's "More info > Run anyway",
    including why each one appears.
  - Opening FMOS, and what the Administrator (Yes/No) prompt looks like when
    FMOS asks to restart as Administrator, including why it says "Unknown publisher".
  - How updates work.
  - How to send logs for help: Logs > Open logs folder, then send the newest file.
  - How to remove FMOS (delete the folder).
  - For the Mac file: `chmod +x` and `xattr -c` before the first run (the
    README's Getting FMOS section already has these).

### 10. [x] Build the GitHub Pages website

**Live** at `https://giomonci.github.io/FMOS/`, served from `docs/`. Checked
on a phone and on Windows, and FMOS downloaded with its button and ran.

**Changed afterwards:** split into a short download page (`index.html`) and a
help page with questions and answers (`help.html`). A small script in
`index.html` shows the Windows or Mac download, or a message on phones and
other computers. Checked in Chrome with Windows, Mac, Linux, and iPhone
browser descriptions. On the live site, a phone shows the "runs on
computers" message, and both Windows PCs got the Windows download.

- Plain `docs/index.html` and `docs/style.css`. No frameworks, no build step.
- One page: what FMOS is, a download button, install steps, updating, what
  FMOS does and does not do, and a link to the GitHub repo.
- Point the download button at
  `https://github.com/GioMonci/FMOS/releases/latest/download/fmos-x64.exe`,
  with a smaller link for `fmos-arm64.exe`.
  That link always serves the newest release, so the site rarely needs editing.
- Make it work on phones, and support light and dark mode.
- Turn on Pages in the repo: Settings > Pages > Deploy from a branch > `main`,
  `/docs`. The site will be at `https://giomonci.github.io/FMOS/`.
- Keep its steps in sync with the README install guide.

### 11. [x] Test the first release with friends

Updating itself already works on Windows (tested with v0.1.1 in step 8), so
this step is mostly about whether someone else can get FMOS running from the
guide alone.

**First friend test passed (2026-10-26):** a friend downloaded FMOS from the
website on Windows, got the blue SmartScreen window, chose "Run anyway", and
FMOS worked.

**v0.1.2 published (2026-11-27)** with the step 12 checks. The files on
GitHub match the local build's fingerprints, and an installed v0.1.1 on the
test mini PC updated itself to 0.1.2 (checksum verified).

**Second friend test passed (2026-12-01):** a friend ran the latest release
on their own PC and it went well. The read-only checks from step 12 found
real problems on that PC, but FMOS could only report them, not repair them.
That makes steps 13 and 14 (the repairs) the most useful next work.

- Have one or two people install FMOS from the website without help.
- Publish a small new version and confirm that their copy updates itself.
- Fix anything confusing in the guide before sharing FMOS more widely.

## Phase 3: Windows OS Repair

### 12. [x] Read-only checks: SFC and DISM health

Verified on Windows 11 (2026-11-27). OS Repair lists, in this order: "Check
system files (SFC)" (`sfc /verifyonly`, moved here from step 14), "Quick
health check (DISM)" (`/CheckHealth`), and "Full health scan (DISM)"
(`/ScanHealth`). All are read-only and need Administrator. SFC comes first
because it checks the files Windows is running; the DISM checks then show
whether Windows can repair them. FMOS adds `/English` to DISM, so its result
sentences can be read on any Windows language, and explains results through
each action's `Findings`. SFC has no English option, so on other languages
FMOS says it could not tell what was found. Progress lines are redrawn in
place on screen, and the log keeps only their final state. SFC writes UTF-16
when its output goes to a program; the runner detects and decodes it. On
macOS, fake DISM output and fake UTF-16 SFC output (with and without a byte
order mark, and fed one byte at a time) gave the right lines and explanations.

**Later (2026-12-01):** these three checks are no longer separate menu items.
They run together as "Scan Windows for damage" (step 14).

**Tested on Windows 11 Pro 25H2 (2026-11-27, test mini PC):**

- [x] Not as Administrator: choosing a check shows the review screen. Y, then
  **No** on the Windows prompt: FMOS keeps running. Y again, then **Yes**: a
  new FMOS opens as Administrator on the same review screen, and nothing runs
  until Y.
- [x] SFC's output is normal text, its "Verification N% complete" line
  updates in place, and it ends with a plain-English result.
- [x] The quick check finishes in seconds with a plain-English result. DISM
  accepts `/English`.
- [x] The full scan shows one progress bar that updates in place. The first
  test added a new line on every update. A captured
  ScanHealth run showed why: when its output goes to a program, DISM writes
  each update as `\r[bar]\r\n` (the lone `\r` comes first), not with a lone
  `\r` at the end like SFC. The runner now treats a line that starts with a
  lone `\r`, right after another such line, as a redraw. Replaying the
  capture through the runner gave one final `100.0%` bar, and FMOS on
  Windows then showed one bar updating in place.
- [x] Esc stops the full scan, and the log says it was stopped.
- [x] The log has a "Result:" line and only one progress bar line.
- On this test PC, both DISM checks said "The component store is
  repairable." SFC found no damage. Keep this for testing step 13.

- Offer `DISM /Online /Cleanup-Image /CheckHealth` and `/ScanHealth` as separate choices.
- Explain the difference: CheckHealth reads already-recorded corruption, while
  ScanHealth does a full scan that takes longer.
- Show and log the result. Never start a repair automatically.

### 13. [ ] Fix Windows files (DISM RestoreHealth, then SFC /scannow)

Priority: the step 11 friend test found real problems that FMOS could only
report. Steps 13 and 14 let FMOS fix them.

**Built (2026-12-01); the first Windows test passed (see below).** After trying separate
items for each check and repair, OS Repair now has just two choices, so a
beginner does not have to know what DISM or SFC are:

- "Scan Windows for damage" (step 14) changes nothing and says "All good!"
  or tells the user to run the fix.
- "Fix Windows files" runs `Dism.exe /Online /English /Cleanup-Image
  /RestoreHealth`, then `sfc /scannow`, as one action. People who already
  know something is broken can go straight here.

An action is now a list of `Steps`, each with its own program and Findings,
and the log has one section per step. The fix changes the system, so it uses
the review screen (Y to go ahead), lists both commands there, cannot be
stopped with Esc, and runs only while a log can be saved. It stops after the
DISM repair unless DISM reports success, because SFC repairs from the files
DISM repairs; the skipped SFC step is shown and logged with the reason. The
DISM Findings check failures first ("The source files could not be...",
"cannot be repaired", then any "Error:"), so a failed repair is never
reported as a success. SFC's three results (no damage, repaired, could not
repair all) are explained on English Windows. Movement also works with W and
S. On Windows, fake output from `cmd /c echo` through the real runner gave
the right overall answer and step lines, and a failed DISM step skipped SFC.

**First Windows test passed (2026-12-01):** the owner ran "Scan Windows for
damage" and "Fix Windows files" on Windows, and both worked. That run found
a bug, now fixed: the task screen stopped listening after the first step
message, so even "Show network details" sat on "Waiting for output...". The
dev version is now `0.1.3-dev`, so dev builds no longer offer the 0.1.2
release as an update. Check off the items below as each is confirmed.

To verify on Windows (the test mini PC said "The component store is
repairable", and the step 11 friend's PC found damage):

- [ ] Not as Administrator: Y restarts FMOS as Administrator on the review
  screen, and nothing runs until Y there.
- [ ] The review screen lists both commands, and says it needs internet and
  may need a restart.
- [ ] Esc and q do not stop it while it runs; the "Please wait" note shows.
- [ ] The screen shows "Step 1 of 2" then "Step 2 of 2", and DISM's progress
  bar updates in place, including the long pause near 62.3%.
- [ ] On the test mini PC: both steps succeed, and the scan afterwards says
  "All good!".
- [ ] Offline: DISM ends with the "could not get the good copies"
  explanation, SFC shows "Not run", and the summary is not a success.
- [ ] The log has a section for each step (command, exit code, Result line),
  and a "Not run" section for a skipped step.

### 14. [ ] Scan Windows for damage (DISM checks, then SFC check)

**Built (2026-12-01); the first Windows test passed (see step 13).** "Scan Windows for damage"
runs the three read-only checks from step 12 as one action: DISM
`/CheckHealth`, DISM `/ScanHealth`, then `sfc /verifyonly`. It always runs
every check, so the user sees everything, and Esc stops it (the remaining
checks are logged as not run). It says "All good!" only when every check
gives a known healthy result; anything else, including output FMOS cannot
read, says something needs attention and points to "Fix Windows files".

To verify on Windows:

- [ ] Already Administrator: it starts right away (read-only, no review).
- [ ] The screen shows "Step N of 3", and both progress styles (DISM's bar
  and SFC's "Verification N% complete") update in place.
- [ ] Esc during step 2 stops it; the summary says "Stopped", and step 3 is
  "Not run".
- [ ] On a healthy PC: "All good!". On a damaged PC: the damaged checks are
  named and the summary points to the fix.
- [ ] When finished, the output is hidden and only the result shows, with
  [OK], [!!], and [--] markers in color. O shows and hides the output.

### 15. [ ] Disk health check (read-only)

- Show basic drive health (for example `Get-PhysicalDisk` HealthStatus).
- Offer a read-only `chkdsk <drive>:` scan with no `/f` or `/r`.
- If problems are found, explain what `chkdsk /f` would do (it may schedule a
  check at restart). Do not run it in this step.

## Phase 4: Windows Tools

### 16. [ ] Install and update software with winget

- Detect winget (App Installer). If it is missing, explain how to get it.
- Show a short curated app list by category: browsers, developer tools, archive
  tools, media, communication, and game launchers.
- The user picks apps and sees the exact package IDs and commands before
  anything installs. Log each install as succeeded or failed.
- List available updates (`winget upgrade`) and let the user choose which apps
  to update. Do not use `--all` by default.

### 17. [ ] Microsoft Store updates

- Open the Store's Downloads and Updates page
  (`ms-windows-store://downloadsandupdates`; check it works on Windows 10 and 11).
- Optionally list Store app updates through winget's `msstore` source.

### 18. [ ] Driver checks and updates

- List devices with problems (for example `pnputil /enum-devices /problem`). Read-only.
- Show the installed GPU and its driver version.
- Open Windows Update's optional updates page for driver updates
  (`ms-settings:windowsupdate-optionalupdates`).
- Link to the GPU vendor's official app or download page (NVIDIA, AMD, Intel).
- Never uninstall or roll back drivers automatically.

### 19. [ ] Microsoft Defender scans

- Check whether Defender is available and active. If another antivirus is in
  charge, say so, and do not try to override it.
- Offer a signature update, then a Quick or Full scan through a trusted
  `MpCmdRun.exe` path.
- Explain that Defender may quarantine or remove threats, depending on its settings.
- Show elapsed time instead of a percentage. Report completion, detections,
  and unresolved threats separately.

## Phase 5: Windows Network

The goal is to help answer "why am I lagging?"

### 20. [ ] Connection overview (read-only)

- Network > Show network details (raw `ipconfig /all`) already exists from
  step 5. This step adds a plain-English overview on top of it.
- Show active adapters, connection type (Wi-Fi or Ethernet), link speed, IP
  address, gateway, and DNS (`Get-NetAdapter`, `Get-NetIPConfiguration`).
- For Wi-Fi, show the network name, signal strength, and band
  (`netsh wlan show interfaces`).
- Explain that link speed is not the same as internet speed.

### 21. [ ] Speed and latency check

- Ping the gateway and a public host. Explain what the result means: slow to
  the gateway points to a local Wi-Fi or cable problem, while slow only past
  the gateway points to the ISP or the internet.
- Windows has no built-in speed test. If the user agrees, offer the official
  Ookla Speedtest CLI through winget, and mention that it has its own license
  to accept. Otherwise, open a speed test website.

### 22. [ ] Devices on the local network

- Show devices the PC already knows about (`Get-NetNeighbor` / `arp -a`).
- Explain the limitation: this only lists devices the PC has recently talked to.
- Active network scanning comes later, only as an explicit choice, and only on
  networks the user owns.

### 23. [ ] What is using the network

- Group open connections by app (`Get-NetTCPConnection` plus process names).
- Live per-app bandwidth is hard to get from a simple command, so open
  Resource Monitor's Network tab (`resmon`) and point the user to it.
- Read-only. FMOS does not end processes in the first version.

## Phase 6: macOS and Debian-based Linux

### 24. [ ] Shared groundwork

- System panel from fastfetch. Offer to install it with Homebrew or apt when it
  is missing. Older Debian and Ubuntu releases may not have fastfetch in apt
  (older Ubuntu LTS releases can use the official fastfetch PPA).
- Root-only commands run through `sudo` and hand the terminal over to the user
  (`tea.ExecProcess`). FMOS never asks for or stores passwords.

### 25. [ ] macOS equivalents

- OS Repair: `diskutil verifyVolume` (read-only) and `softwareupdate --list`.
  macOS has no SFC equivalent because the system volume is sealed. Say so
  instead of pretending.
- Tools: Homebrew installs and updates (`brew install`, `brew outdated`).
- Network: `networkQuality` (built-in speed test), `nettop` (per-app network
  usage), and `arp -a`.

### 26. [ ] Debian-based Linux equivalents

Linux support is for Debian-based systems only: anything that uses apt and
dpkg (Debian, Ubuntu, Linux Mint, Pop!_OS, and similar). Read
`/etc/os-release` and check that `ID` or `ID_LIKE` includes `debian`. On any
other distribution, say plainly that Linux actions are not available there
yet, instead of running apt commands that do not exist.

- OS Repair: `systemctl --failed`, `journalctl -p err -b`, and drive health
  through `smartctl` (all read-only). Package fixes such as
  `dpkg --configure -a` and `apt --fix-broken install` change the system and
  need confirmation.
- Tools: apt installs and updates, `fwupdmgr get-updates`, and
  `ubuntu-drivers list` on Ubuntu and its derivatives only (it does not exist
  on plain Debian).
- Network: `ip addr`, `nmcli` (only when NetworkManager is installed; plain
  Debian may not use it), `ip neigh`, `ss -tunp`, and `nethogs` (per-app
  bandwidth, needs sudo).
- Never run `fsck` on a mounted filesystem.

### 27. [ ] Debian-based Linux: update packages

- "Update all packages": first `sudo apt update` (refresh the package lists),
  then show what would change with `apt list --upgradable` (read-only), then
  `sudo apt upgrade` only after the review screen and **Y**.
- Hand the terminal over (`tea.ExecProcess`) so sudo can ask for the password
  and apt can ask its own questions. FMOS never asks for or stores passwords.
- Use `apt upgrade`, never `full-upgrade`, `dist-upgrade`, or `autoremove`,
  which can remove packages. Explain that a restart may be needed when
  `/var/run/reboot-required` exists afterwards.
- Log the commands, exit codes, and the list of upgraded packages.

### 28. [ ] Debian-based Linux: check packages for problems (read-only)

Be honest: no tool can prove that a package is not malicious. FMOS can look
for the warning signs that existing tools already check, and explain them.

- Installed files that do not match their package (signs of tampering or
  disk damage): `debsums -s` (read-only; offer to install `debsums` with apt
  if it is missing, only after the user confirms).
- Packages that did not come from the system's configured repositories, for
  example ones installed from a downloaded `.deb` or a third-party source:
  `apt list --installed` and `apt-cache policy`, then list the packages whose
  only source is the local install. Explain that this is not proof of
  malware, only something to look at.
- Extra package sources the user may not know about: list the files in
  `/etc/apt/sources.list` and `/etc/apt/sources.list.d/` (read-only).
- Optional rootkit check with `rkhunter --check --sk` or `chkrootkit` (they
  need sudo, and they are often wrong about harmless files). Install only
  after the user confirms, and explain that a warning needs a closer look,
  not panic.
- Never remove or change a package from this check. If something looks wrong,
  explain it and point to the log so the user can ask for help.

## Phase 7: Wider distribution

### 29. [ ] More platforms and package managers

- `fmos-macos` is already in releases (from step 8). Add `fmos-linux` once the
  Debian-based Linux features exist, in both release scripts and the update checker.
- Publish to winget so people can run `winget install` and `winget upgrade`.
  This needs a manifest pull request to `microsoft/winget-pkgs` for each release.
- Add a Homebrew tap for macOS.
- Add Windows code signing (SmartScreen) and macOS notarization (Gatekeeper)
  if the warnings become a real problem.
- Automate releases with GitHub Actions or GoReleaser once they are frequent.
- Add an installer only if a portable exe stops being enough.

### 30. [ ] Verify the full workflow

- Test on disposable Windows VMs before running repair features on a PC you care about.
- Cover these cases: standard and admin users, declined UAC, offline use, a log
  folder that cannot be written, Defender turned off or replaced by another
  antivirus, missing winget, command failures, failed updates, and small
  terminal windows.
- Update `README.md` and the website with the final download, usage, risk, and
  recovery guidance.
- Tests and CI stay deferred unless they are requested separately.

## Later ideas (parked)

- A "Get help" menu item for helping people remotely. It opens the logs folder
  so they can send logs, and it opens Windows Quick Assist, which is built into
  Windows, for remote help.
- Non-interactive subcommands for scripting (`fmos repair --sfc`).
- Guided browser notification cleanup for Edge and Chrome, which helps with
  fake "virus" pop-ups. Guided first. Automate only what can be safely verified
  and restored.
- GPU driver help: Game Ready vs Studio vs professional drivers, and verified
  official downloads.
- Maintenance presets (office, engineering, gaming) and client-ready reports.
- An optional active network scan of the user's own network.
- View logs inside FMOS.
- Clean up old logs automatically (for example, keep the newest 50). Only ever
  delete FMOS's own `fmos-*.txt` files, never anything else in the folder.
- Screenshots in the install guide and on the website (the FMOS window and the
  Windows warnings), only if people get stuck without them. Pictures of Windows
  warnings go out of date when Microsoft changes their look.

## Scope boundaries

- No automatic registry cleaning, bulk file deletion, browser profile resets,
  driver removal, forced restarts, or disk and partition changes.
- No `chkdsk /f`, `chkdsk /r`, or `fsck` without an explicit explanation and confirmation.
- No silent updates. FMOS may check for updates, but it installs one only
  after the user confirms.
- No background service, telemetry, or remote control built into FMOS.
- No scanning of networks the user does not own.
- Add dependencies, config files, and abstractions only when a feature needs them.
