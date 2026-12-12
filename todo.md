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

## Check at the next release

- [ ] The Updates screen links to the release page instead of showing the
  release notes (built after 0.1.4). After publishing 0.1.5, open a
  `0.1.5-dev` build's Updates screen: it should offer 0.1.5, show the link,
  and fit the window. Copies up to 0.1.4 still print the notes, so keep
  release notes to a few short lines.

## Phase 3: Windows OS Repair

## Phase 4: Windows Tools

### 18. [ ] Driver checks and updates

Built, waiting to be verified. Tools > Drivers has Check drivers next to the
existing Graphics card app (the vendor links, from step 16b), and a new
Tools > Windows Update group has two Link entries:

- **Check drivers** (`check-drivers`, read-only, no admin): two fixed
  PowerShell scripts in `drivers_windows.go`. One lists devices with a
  problem code (`Win32_PnPEntity`), with what each common code means. Code
  22 (turned off) counts as fine, and code 45 (not plugged in) is left out.
  The other lists each graphics card's driver version and date
  (`Win32_VideoController`), with NVIDIA's short version (such as 560.94), and
  flags the basic display driver or a driver over a year old. Both end with
  an "FMOS result:" line, so the verdict works in every Windows language.
  `pnputil` was not used, because its output is translated and gives no
  result line to read.
- **Windows Update** (`windows-update`): opens `ms-settings:windowsupdate`,
  where Windows installs its regular updates and important drivers.
- **Optional updates** (`optional-updates`): opens
  `ms-settings:windowsupdate-optionalupdates`. It was first called "Optional
  driver updates", but that page also holds preview updates, so it is named
  after the page, and its note says where the drivers are.
- Nothing uninstalls, rolls back, or changes drivers, and FMOS never changes
  Windows Update's settings.

Tested on Windows 11 on 2026-12-11 (`.claude/docs/testing.md`): both
scripts on real hardware, and with made-up devices for every result
(missing driver, unknown code, turned off only, basic display driver, old
NVIDIA driver, no graphics). Settings opened on Windows Update > Optional
updates.

To verify on Windows:

- [ ] Tools > Check drivers runs, lists your graphics drivers with versions
  and dates, and gives a sensible verdict.
- [ ] Tools > Windows Update opens Settings on the main Windows Update page.
- [ ] Tools > Optional updates opens Settings on Optional updates, and the
  note says to look under "Driver updates".
- [ ] All three are in the session log.
- [ ] If you have a PC with a device problem (a yellow mark in Device
  Manager), Check drivers lists it.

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
- On Windows 10: Tools > Update Store apps opens the Store on its updates
  page (step 17 was only checked on Windows 11).
- Update `README.md` and the website with the final download, usage, risk, and
  recovery guidance.
- Tests and CI stay deferred unless they are requested separately.

## Later ideas (parked)

- Idle screen: after a few minutes with no key pressed on the main menu,
  the skull takes over the screen (drifting, looking around, a tip in its
  bubble) until any key is pressed. Never while an action runs or a result
  is showing.
- More animations from the ASCII Art Archive (as intros, idle screens, or
  mascots). Each keeps its artist's credit, and must fit a 120x30 window.

- FMOS icon: a pixel-art skull on the .exe (File Explorer, shortcuts, Start).
  The art is already drawn: `winres/make-icon.go` makes PNGs from 16 to 256
  pixels, and `winres/winres.json` lists them. Still to do: turn them into
  `cmd/fmos/rsrc_windows_amd64.syso` and `_arm64.syso`, either with the
  go-winres tool (run only when the icon changes) or a small FMOS-only
  generator; then reuse the icon for the website. The taskbar shows Windows
  Terminal's icon while FMOS runs there, so this changes the file's icon only.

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
- A Settings screen, once there is a setting that is not about the mascot
  (such as how many old logs to keep, above). Turn the Mascot menu item into
  Settings instead of adding another item, with one row per choice: mascot,
  intro animation on or off, and how many logs to keep. Until then, Mascot
  already holds the only two settings.
- Website design pass. The site is now one simple page (download, a picture
  of FMOS, what it does, getting started), dark by default with a light mode.
  The old help page was removed; its answers are in the README. Old links to
  `help.html` now show GitHub's "not found" page, so add a help page or a
  redirect back if friends have it bookmarked.
- Screenshots in the install guide and on the website (the FMOS window and the
  Windows warnings), only if people get stuck without them. Pictures of Windows
  warnings go out of date when Microsoft changes their look.
