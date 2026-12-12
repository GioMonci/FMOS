# FMOS: Done

Finished steps from `todo.md`, with the same step numbers. Each one was
verified on a real machine before it moved here. The rules these steps
settled are in `.claude/docs/`.

## Decisions

- **Who it's for:** the owner, their friends, and people whose PCs they
  built. Mostly non-technical people.
- **Built with:** Go, Bubble Tea v2, and Lip Gloss v2. This replaced an
  earlier C++ start and a C#/.NET plan.
- **Platforms:** Windows first, then macOS and Debian-based Linux.
- **Distribution:** one portable program per computer on GitHub Releases, no
  installer. FMOS updates itself only after the user says yes.
- **Logs:** one file per session in the user's app-data folder, reached with
  Logs > Open logs folder.
- **Website:** one plain HTML/CSS page on GitHub Pages from `docs/`, dark by
  default with a light mode. The README is the full guide.

## Phase 1: Go foundation and TUI

### 1. Replace the C++ foundation with Go
Rewrote FMOS in Go with `fmos --help` and `--version`. Builds and runs on
Windows and macOS.

### 2. Build the TUI skeleton
The System panel and the menu, keyboard navigation with hints, "Coming soon"
sections, and panels that stack in narrow windows. Works when you
double-click `fmos-x64.exe`.

### 3. Add the system info panel
Shows the OS, CPU, GPU, RAM, disk, uptime, user, and admin status. It comes
from one PowerShell query on Windows and from fastfetch on macOS and Linux,
and loads in the background. Values it cannot read show "Unknown" with a
reason.

### 4. Add session logging
One log file per session in the app-data folder, with a summary at the end
and an "Open logs folder" button. If logs cannot be saved, FMOS shows a
warning and keeps running. Checked on macOS and Windows.

### 5. Add the command runner
`internal/runner` runs programs by full path and shows live output and
elapsed time. It reports every possible ending and logs each run. Its first
action was Network > Show network details. Checked with `ifconfig` on macOS
and `ipconfig /all` on Windows.

### 6. Add admin detection and the action review screen
A review screen that needs Y appears before system-changing and admin
actions. "Restart FMOS as Administrator" reopens FMOS on the same screen with
`--open <id>`. Checked on Windows 11 on 2026-11-27, choosing both Yes and No
on the Windows prompt.

### 7. Add update checking and self-update
FMOS checks GitHub in the background and asks before updating. It checks the
SHA-256 checksum, keeps the old program as `.old`, and cleans it up on the
next start. A real update to v0.1.1 worked on macOS and Windows, and a
tampered download was rejected.

## Phase 2: First release for friends

### 8. Set up the release process and publish the first release
`scripts/release.sh` and `release.ps1` build, add checksums, and check their
own work. v0.1.1 was the first release. v0.1.2 was built on Windows on
2026-11-27, and the files on GitHub match the local build.

### 9. Write the install guide in the README
A beginner install guide covering which file to download, SmartScreen, the
Administrator prompt, updates, sending logs, and removing FMOS. A friend got
through it with no screenshots on 2026-10-26.

### 10. Build the GitHub Pages website
Live at https://giomonci.github.io/FMOS/, with a download page and a help
page. A small script picks the right download for each computer. Checked on a
phone, Windows, and macOS.

### 10b. One-page website
The site became one simple page: the download, the real main screen, what
FMOS does, and getting started. Dark by default, light when the browser asks
for it, with a button that remembers the choice. The help page's answers
moved to the README. Checked on 2026-12-06.

### 11. Test the first release with friends
On 2026-10-26, a friend installed FMOS from the website without help. On
2026-11-27, v0.1.1 updated itself to v0.1.2. On 2026-12-01, a second friend's
PC turned up real Windows damage, which made the repair steps the next
priority.

## Phase 3: Windows OS Repair

### 12. Read-only checks: SFC and DISM health
`sfc /verifyonly`, DISM `/CheckHealth`, and DISM `/ScanHealth`, explained
through `Findings`. Progress bars update in place, and the UTF-16 output is
decoded. Checked on Windows 11 Pro 25H2 on 2026-11-27. On 2026-12-01 the
three checks were merged into "Scan Windows for damage" (step 14).

### 13. Fix Windows files (DISM RestoreHealth, then SFC /scannow)
Runs `Dism.exe /Online /English /Cleanup-Image /RestoreHealth`, then
`sfc /scannow`, after the review screen and Y. It cannot be stopped, and it
skips SFC unless DISM succeeds. Every checklist item passed on Windows on
2026-12-05: the Administrator restart, offline failure, and the log sections.

### 14. Scan Windows for damage (DISM checks, then SFC check)
Read-only: DISM `/CheckHealth`, DISM `/ScanHealth`, then `sfc /verifyonly`.
Esc stops it, and it says "All good!" only when every check is healthy.
Every checklist item passed on Windows on 2026-12-05, on healthy and damaged PCs.

### 15. Disk health check (read-only)
"Check drive health" (a fixed `Get-PhysicalDisk` PowerShell script, no admin)
and "Scan drive C: for errors" (`chkdsk C:` with no `/f` or `/r`, admin, Esc
stops it). If errors are found, FMOS explains `chkdsk /f` and never runs it.
Every checklist item passed on Windows on 2026-12-05.

### 15b. Clearer screens that fit the window
Every screen fits the window and scrolls when its content is longer. A top
line shows where you are, sections get the full width with grouped actions
and colored tags, the review screen lists every full command, and the
running screen has a step list beside a scrollable output box. Every
checklist item passed on Windows on 2026-12-05.

### 15c. Mascot: a talking skull, and a Mascot menu
A skull by Daniel C. Au (dcau) sits on the main screen, credited in the
code and the README. Its eyes look around and its jaw moves while it shares
PC tips and says how scans went. The Mascot menu picks Skull or None, saved
in a small settings file next to the logs. Every checklist item passed on
Windows on 2026-12-05.

### 15d. Intro animation
When FMOS opens, scrambled characters decode into the dcau skull and "FMOS"
in block letters, then the finished logo stays for a few seconds. Any key
skips it, it never plays when FMOS reopens itself, and the Mascot menu turns
it off. The main screen also gained a clock, and the skull got its own
column so it fits a default 120x30 window. Every checklist item passed on
Windows on 2026-12-05.

### 15e. More mascots: a devil and a cow
The Mascot menu offers Skull, Devil, Cow, and None, each with its own art,
used on the main screen, the Mascot screen, and in the intro. Tall mascots
get a column beside the PC details; the wide devil goes on the right with
its speech bubble above it. The devil keeps its "eViL" signature, and the
cow was drawn for FMOS. Every checklist item passed on Windows on
2026-12-06, and both archive pieces are credited with their source pages.

### 15f. Mascot eyes and blinking
The devil's eyes sit in its eye sockets and change with where it looks
(`^ ^`, `< <`, `> >`). All three mascots blink (`- -`) twice about every 11
seconds on the main screen. Checked on Windows on 2026-12-06.

### 15g. Delete old logs
Logs > Delete old logs deletes earlier sessions' `fmos-*.txt` logs after Y,
always keeps the current session's log, and notes it in that log. Checked on
Windows on 2026-12-06.

## Phase 4: Windows Tools

### 16a. Install apps (winget)
Tools > Install apps: a pick screen of eight apps (Firefox, Chrome, Discord,
Steam, VS Code, Git, 7-Zip, VLC), checked app by app with `winget list --id`
so installed ones are marked and cannot be ticked (nothing can be ticked
until that check finishes). The review shows each full `winget install`
command; installs run silently, accept the license terms, and one failing
does not stop the others. Declining an installer's Windows permission
prompt cancels that app cleanly. Every checklist item passed on Windows on
2026-12-06.

### 16b. Graphics card app
Tools > Graphics card app matches the System panel's GPU names to NVIDIA
App, AMD Software: Adrenalin Edition, or Intel Driver & Support Assistant
(all three when it cannot tell) and opens the official page in the browser,
noted in the log. The matching (`actions.MatchGPUApps`) is shared for step
18. Checked on Windows on 2026-12-06.

### 16c. Update apps (winget)
Tools > Update apps lists `winget upgrade --source winget` (read by column
position) with nothing ticked, then runs one `winget upgrade --id <ID>
--exact ...` per ticked app after the review and Y, never `--all`. Every
checklist item passed on Windows on 2026-12-06, including a real update, a
declined permission prompt, and the "everything is up to date" screen.

### 17. Microsoft Store updates
Tools > Update Store apps opens the Store's "Updates & downloads" page
(`ms-windows-store://downloadsandupdates`), notes it in the log, and says to
click "Check for updates". Listing Store updates through winget's `msstore`
source was dropped, because it did not list any installed Store apps.
Checked on Windows 11 on 2026-12-11; Windows 10 is left for step 31.

### 18. Driver checks and updates
Tools > Check drivers lists devices with a Windows problem code and each
graphics driver's version and date (with NVIDIA's short version), from two
fixed read-only PowerShell scripts whose result lines work in every Windows
language. Tools > Windows Update and Optional updates open those Settings
pages. Checked on Windows 11 on 2026-12-11; a real device problem was only
tested with made-up devices, so it is left for step 31.

### 19. Microsoft Defender scans
Tools > Check virus protection shows which antivirus is in charge and
Defender's definitions, scans, and unremoved threats. Quick and Full virus scan
check that Defender is in charge (never overriding another antivirus), update
its definitions, scan with `MpCmdRun.exe`, then report what was found. The
review screen lists one line per step; the letter O shows the exact commands.
Checked on Windows 11 on 2026-12-11; a real detection, another antivirus, and
scanning without Administrator are left for step 31.
