# FMOS To-Do

What comes next, in order. Finished steps are summarized in `done.md` (step
numbers stay the same in both files, because code and docs refer to them).
The rules for every step are in `AGENTS.md`.

Windows first: build and verify each feature on Windows before porting it.
Check an item off only after it has been verified on a real machine or VM;
then move the step to `done.md` with a short summary.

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

## Phase 3: Windows OS Repair

### 13. [ ] Fix Windows files (DISM RestoreHealth, then SFC /scannow)

**Built (2026-12-01); first Windows run worked.** OS Repair has two choices:
"Scan Windows for damage" (step 14) and "Fix Windows files", which runs
`Dism.exe /Online /English /Cleanup-Image /RestoreHealth`, then
`sfc /scannow`. It uses the review screen (Y), cannot be stopped, needs a
working log, and skips SFC unless DISM reports success. Failure Findings are
checked before success ones.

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

**Built (2026-12-01); first Windows run worked.** Runs DISM `/CheckHealth`,
DISM `/ScanHealth`, then `sfc /verifyonly` as one read-only action. It always
runs every check, and Esc stops it. It says "All good!" only when every check
gives a known healthy result; otherwise it points to "Fix Windows files".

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

### 20. [ ] Monitor PC: what is using the computer over time (read-only)

Why: the owner's PC once ran its fans at 100% while nobody was using it, and
they stopped as soon as someone sat down. Task Manager cannot show what
happened while nobody was watching. The usual cause is Windows' own idle
maintenance (Defender scans, Windows Update, search indexing, .NET
recompiling), which runs when the PC is idle and stops when it is used. Crypto
miners hide the same way, so the monitor records whether the user was away.

How it works:

- "Monitor PC" records only while its screen is open. FMOS never monitors in
  the background, and there is no service or scheduled task. Leaving the
  screen, pressing **Stop**, or quitting ends it and saves the results.
- Every few seconds (for example 5), take one read-only sample of running
  processes: PID, name, full program path, CPU %, and memory. Keep only the
  top 10 or so per sample, so an overnight run stays small.
- Record whether the user was away at each sample (no keyboard or mouse input
  for a few minutes, `GetLastInputInfo`). This shows what ran only while
  nobody was there.
- Use `golang.org/x/sys/windows` (already a dependency): process list
  (`CreateToolhelp32Snapshot`), CPU time (`GetProcessTimes`, the difference
  between samples), and path (`QueryFullProcessImageName`). No new
  dependency, no PowerShell for every sample. `typeperf` was considered, but
  its CSV has one column per process and no paths.
- Without Administrator, some system processes cannot be read. Say how many
  were skipped, and suggest restarting as Administrator for the full picture.
  It should still work without admin.
- Sleep: a sleeping PC runs nothing, so nothing can be recorded. While the
  monitor runs, ask Windows to stay awake (`SetThreadExecutionState` with
  `ES_SYSTEM_REQUIRED | ES_CONTINUOUS`, but not the display flag, so the
  screen can still turn off). This ends when monitoring stops or FMOS closes,
  and it changes no settings. Say so on screen.
- On screen while running: elapsed time, number of samples, the current top 5,
  and "Do not close this window. Press Stop when you are back."

Results:

- Save the samples as CSV in the logs folder
  (`fmos-monitor-YYYY-MM-DD_HH-MM-SS.csv`), written as it goes, so closing
  the window by accident keeps what was collected. Columns: time, user away
  (yes/no), PID, name, path, CPU %, memory MB.
- When stopped, show the "top offenders": the processes with the highest
  average and peak CPU and memory, how long each was busy, and how much of
  that was while the user was away. Show them as a simple text bar chart that
  does not rely on color alone.
- For the top offenders, show the program path and whether it has a valid
  digital signature (a fixed, read-only `Get-AuthenticodeSignature` call, run
  once at the end). Explain in plain English: a Microsoft-signed program in
  `C:\Windows` is normal; an unsigned program running from `AppData` or
  `Temp` while the PC was idle deserves a closer look (and a Defender scan,
  step 19). Never claim something is or is not a virus.
- Write a summary to the session log: start, end, duration, sample count,
  admin status, the top offenders, and the CSV's name.
- The CSV opens in Excel for detailed graphs. An HTML report with a chart
  could come later if the text chart is not enough.
- Read-only: FMOS never ends, suspends, or deletes processes from this screen.

Questions to settle when building it:

- Also record GPU use? Miners and games load the GPU, not the CPU.
  Per-process GPU comes from the `\GPU Engine(*)\Utilization Percentage`
  performance counter, which is harder to read. Possibly add it after CPU and memory work.
- Disk activity per process (`GetProcessIoCounters`)? Cheap to add if useful.
- macOS and Linux later (`ps`/`top`), once the Windows version is verified.

## Phase 5: Windows Network

The goal is to help answer "why am I lagging?"

### 21. [ ] Connection overview (read-only)

- Network > Show network details (raw `ipconfig /all`) already exists from
  step 5. This step adds a plain-English overview on top of it.
- Show active adapters, connection type (Wi-Fi or Ethernet), link speed, IP
  address, gateway, and DNS (`Get-NetAdapter`, `Get-NetIPConfiguration`).
- For Wi-Fi, show the network name, signal strength, and band
  (`netsh wlan show interfaces`).
- Explain that link speed is not the same as internet speed.

### 22. [ ] Speed and latency check

- Ping the gateway and a public host. Explain what the result means: slow to
  the gateway points to a local Wi-Fi or cable problem, while slow only past
  the gateway points to the ISP or the internet.
- Windows has no built-in speed test. If the user agrees, offer the official
  Ookla Speedtest CLI through winget, and mention that it has its own license
  to accept. Otherwise, open a speed test website.

### 23. [ ] Devices on the local network

- Show devices the PC already knows about (`Get-NetNeighbor` / `arp -a`).
- Explain the limitation: this only lists devices the PC has recently talked to.
- Active network scanning comes later, only as an explicit choice, and only on
  networks the user owns.

### 24. [ ] What is using the network

- Group open connections by app (`Get-NetTCPConnection` plus process names).
- Live per-app bandwidth is hard to get from a simple command, so open
  Resource Monitor's Network tab (`resmon`) and point the user to it.
- Read-only. FMOS does not end processes in the first version.

## Phase 6: macOS and Debian-based Linux

### 25. [ ] Shared groundwork

- System panel from fastfetch. Offer to install it with Homebrew or apt when it
  is missing. Older Debian and Ubuntu releases may not have fastfetch in apt
  (older Ubuntu LTS releases can use the official fastfetch PPA).
- Root-only commands run through `sudo` and hand the terminal over to the user
  (`tea.ExecProcess`). FMOS never asks for or stores passwords.

### 26. [ ] macOS equivalents

- OS Repair: `diskutil verifyVolume` (read-only) and `softwareupdate --list`.
  macOS has no SFC equivalent because the system volume is sealed. Say so
  instead of pretending.
- Tools: Homebrew installs and updates (`brew install`, `brew outdated`).
- Network: `networkQuality` (built-in speed test), `nettop` (per-app network
  usage), and `arp -a`.

### 27. [ ] Debian-based Linux equivalents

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

### 28. [ ] Debian-based Linux: update packages

- "Update all packages": first `sudo apt update` (refresh the package lists),
  then show what would change with `apt list --upgradable` (read-only), then
  `sudo apt upgrade` only after the review screen and **Y**.
- Hand the terminal over (`tea.ExecProcess`) so sudo can ask for the password
  and apt can ask its own questions. FMOS never asks for or stores passwords.
- Use `apt upgrade`, never `full-upgrade`, `dist-upgrade`, or `autoremove`,
  which can remove packages. Explain that a restart may be needed when
  `/var/run/reboot-required` exists afterwards.
- Log the commands, exit codes, and the list of upgraded packages.

### 29. [ ] Debian-based Linux: check packages for problems (read-only)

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

### 30. [ ] More platforms and package managers

- `fmos-macos` is already in releases (from step 8). Add `fmos-linux` once the
  Debian-based Linux features exist, in both release scripts and the update checker.
- Publish to winget so people can run `winget install` and `winget upgrade`.
  This needs a manifest pull request to `microsoft/winget-pkgs` for each release.
- Add a Homebrew tap for macOS.
- Add Windows code signing (SmartScreen) and macOS notarization (Gatekeeper)
  if the warnings become a real problem.
- Automate releases with GitHub Actions or GoReleaser once they are frequent.
- Add an installer only if a portable exe stops being enough.

### 31. [ ] Verify the full workflow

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
