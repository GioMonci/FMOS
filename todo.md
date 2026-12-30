# FMOS To-Do

What comes next, in order. Finished steps are summarized in `done.md` (step
numbers stay the same in both files, because code and docs refer to them).
The rules for every step are in `AGENTS.md`.

Windows first: build and verify each feature on Windows before porting it.
Check an item off only after it has been verified on a real machine or VM;
then move the step to `done.md` with a short summary.

## The plan from here

1. Test steps 20 to 24 on the Windows work PC at home.
2. On the same PC, check that the icon shows and that the file details name
   GioMonci (step 32).
3. When all of that is checked, release 0.1.6.
4. Then build the Gaming menu for Windows (step 33), for 0.1.7.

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

## Test on the Windows work PC at home (before releasing 0.1.6)

Steps 20 to 24 are built, but only lightly tested or, for step 22, not yet run
on Windows at all. None of this can be checked on the Mac. Use a fresh
`build/dev/fmos-x64.exe`. Each step's "Not yet run" notes have the details.

- [ ] Step 20, Monitor PC: restart as Administrator from its review screen,
  then a long or overnight recording. The PC stays awake, and the results
  make sense.
- [ ] Step 21, Connection overview: with a network cable, and with Location
  turned off.
- [ ] Step 22, Why am I lagging? and Internet speed test: see step 22 for the
  list. This one is new, so test it first.
- [ ] Step 23, Devices on your network: with a cable, or on a busier network.
- [ ] Step 24, What is using the network: during a game or call. In Resource
  Monitor's Network tab, "Total (B/sec)" is the real column name.
- [ ] Step 32, the icon: it shows on the desktop, in File Explorer, and on a
  shortcut.
- [ ] Step 32, GioMonci as the author: right-click the program > Properties >
  Details shows it in the copyright line, and pointing at the file in File
  Explorer shows it as the company. The Administrator and SmartScreen warnings
  still say "unknown publisher". That is expected until releases are signed.
- [ ] For step 33, while at that PC: run its two read-only commands and keep
  the output.

## Check at the next release

- [ ] After publishing 0.1.6, run the real 0.1.5 download: its Updates screen
  should offer 0.1.6 with the link to the release page, and installing it
  should work. (The link itself was checked with a `0.1.5-dev` build on
  2026-12-11.) Copies up to 0.1.4 still print the notes, so keep release
  notes to a few short lines.

## Phase 3: Windows OS Repair

## Phase 4: Windows Tools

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

Settled: GPU and disk are both recorded (decided 2026-12-11). macOS and
Linux come later (`ps`/`top`), once the Windows version is verified.

Built (waiting for a check on Windows):

- Tools > Monitor PC (read-only) needs Administrator, so it sees every
  process (decided 2026-12-12; without it about 120 processes were hidden).
  Not as Administrator, the review screen offers Y to restart as
  Administrator, and the new copy starts recording right away.
  `internal/monitor` samples every 5 seconds through `x/sys/windows` and
  System32 DLLs (no PowerShell per sample). "Away" is 3 minutes without
  input; "busy" is at least 5% of the processor or graphics card. Esc stops
  and shows results, and Q stops and quits.
- Disk is Windows' I/O counter, which also counts network and data passed
  between programs, so the screen calls it "reads and writes".
- GPU comes from the performance counter through `pdh.dll` (English counter
  name, about 1 ms a read). The counter list is rebuilt every minute so
  programs that start later are included. Processes FMOS cannot open (such
  as `dwm.exe` without admin) still show their GPU use.
- CSV: `fmos-monitor-*.csv` in the logs folder, with a BOM for Excel and the
  top 5 per measure per sample. Logs > Delete old logs includes old
  recordings but keeps this session's.
- Results: text bar charts for processor, graphics card, memory, and reads
  and writes, with busy time and busy-while-away; then the busiest
  programs' paths and signatures (`Get-AuthenticodeSignature`, paths passed
  as base64) with plain-English advice. Summary and signatures go in the
  session log.
- Tested here: a 16-second recording without admin (screens, CSV, log), the
  admin review screen up to Y, GPU numbers matched Windows' own counter,
  and the signature check on Windows, signed, unsigned, and missing files.
  Not yet run: a long or overnight recording, sleep being held off, the
  restart as Administrator and a recording as Administrator, and a real
  busy program while away.

Possible next additions, after the long test shows whether they are needed:

- A timeline on the results screen. The charts show averages but not when
  something was busy. Add one row of bar characters (▁▂▃▅▇) for total
  processor use, one for the graphics card, and a row marking when the user
  was away, with a few times underneath. That would show "busy only while
  away" at a glance. Keep per-sample totals in `monitor.Summary`, which is
  small even overnight. No new dependency.
- If the timeline is not enough: an HTML report with an SVG chart that
  opens in the browser, with labels and what was running at each point.
  Plain text written by Go, so no new dependency. Not a PNG: drawing text
  in an image needs a font package.

### 32. [ ] FMOS icon and file details

- An icon for the Windows `.exe`, and GioMonci as its author, for 0.1.6.
- macOS and Linux later (Phase 6): a Mac program needs an `FMOS.app` to have
  an icon, and Linux needs a shortcut file and an image next to the program.

Built (waiting for a check on Windows):

- The icon is FMOS in stacked cyan letters, the same at every size.
- The file details have the name, GioMonci (company and copyright), and the
  version. Windows still says "unknown publisher", which only signing fixes.
- The website's browser tab uses the stacked letters.
- Not yet run: `scripts/release.ps1` with its new check of the file details.
- To check on Windows: the icon on the desktop, in File Explorer (small to
  extra large), and on a shortcut; Properties > Details; and that FMOS and
  its restart as Administrator still work.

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

Built (waiting for a check on Windows):

- Network > Connection overview (read-only, no admin) runs one fixed
  PowerShell script and shows its plain-English output, with no Findings,
  because the overview is the result (like Show network details).
- Per physical adapter: connected, not connected, or turned off; Wi-Fi or
  cable; link speed; IPv4 address (from the router, set by hand, or a
  169.254 address Windows made up); gateway; DNS (named when it is the
  router, Cloudflare, Google, Quad9, or OpenDNS); and whether Windows reached
  the internet (the connection profile's level, a number). Active virtual
  adapters (VPNs, virtual machines) are listed with a note about lag.
- Wi-Fi from `netsh wlan show interfaces`, reading only values that look the
  same in every language: the "SSID" line (the network profile's name if it
  is missing), signal "%", band "GHz", and "802.11xx" (shown as Wi-Fi 4 to
  7). When netsh shares none of them, the screen says to turn on Location.
- "What this means" ends with one line per finding: not connected, no
  address from the router, no internet, weak or fair signal, 2.4 GHz, both
  Wi-Fi and cable, and link speed versus internet speed.
- Tested here: the real screens and log on Wi-Fi (connected) with an
  unplugged USB Ethernet adapter, about 3 seconds. Made-up cases through
  stubbed commands: weak 2.4 GHz Wi-Fi, a 169.254 address, no gateway, a
  VPN, a turned-off adapter, German-style netsh output, and netsh's
  Location message.
- Not yet run: Location turned off for real, a connected cable, a
  non-English Windows, and a PC with no Wi-Fi adapter. Output lines are cut,
  not wrapped, in windows narrower than about 120 columns, as for Show
  network details.

### 22. [ ] Speed and latency check

- Ping the gateway and a public host. Explain what the result means: slow to
  the gateway points to a local Wi-Fi or cable problem, while slow only past
  the gateway points to the ISP or the internet.
- Windows has no built-in speed test. If the user agrees, offer the official
  Ookla Speedtest CLI through winget, and mention that it has its own license
  to accept. Otherwise, open a speed test website.

Decided 2026-12-30: 0.1.6 only opens a website (fast.com), so there is nothing
to install and no license to accept. The Ookla CLI can come later.

Built (waiting for a check on Windows):

- Network > Why am I lagging? (read-only, no admin): one fixed PowerShell
  script pings the router and 1.1.1.1 (or 8.8.8.8) in turn, 20 times each,
  with .NET's Ping, so the Windows language does not matter. It takes about
  10 seconds, or up to a minute when nothing answers.
- The script only prints facts. `explainLatency` in
  `internal/actions/latency.go` works out the averages and the advice, through
  the new `Explain` field of a step, and its text is in the log too.
- The internet result decides whether there is a problem, because many
  routers answer pings slowly or never. Then the router's result decides
  whether to blame the Wi-Fi or cable, or something past the router.
- Network > Internet speed test is a link entry that opens fast.com.
- Tested on the Mac: the advice for 18 made-up situations, and the real
  screens and log with made-up pings. The PowerShell script has never run.
- To check on Windows: the script runs without errors; the numbers are close
  to `ping 1.1.1.1` and to pinging the router; "Connection:" says Wi-Fi or
  network cable correctly; Esc stops it; Wi-Fi turned off; the router on but
  its internet unplugged; a VPN; and fast.com opens in the browser.

### 23. [ ] Devices on the local network

- Show devices the PC already knows about (`Get-NetNeighbor` / `arp -a`).
- Explain the limitation: this only lists devices the PC has recently talked to.
- Active network scanning comes later, only as an explicit choice, and only on
  networks the user owns.

Built (waiting for a check on Windows):

- Network > Devices on your network (read-only, no admin): one fixed
  PowerShell script, output shown as the result like the connection
  overview. Per connected physical adapter: this PC's address, then each
  device in `Get-NetNeighbor` (IPv4) with its IP, MAC, when it was seen
  ("just now" for Reachable, "earlier" for Stale; states read as numbers),
  and notes: "your router" (the gateway), a name if the DNS server knows one
  (`Resolve-DnsName -DnsOnly`, never asking the device), and "private MAC"
  for made-up addresses. Multicast and broadcast entries are left out.
- The explanation says it only lists devices the PC talked to recently,
  that FMOS did not scan, and what to do about an unknown device.
- Tested here: real screens and log on Wi-Fi (router and one other
  device, about 2 seconds). Names from DNS did not show here, because this
  router does not answer PTR lookups. Not yet run: a router that does, a
  connected cable, and a busier network.

### 24. [ ] What is using the network

- Group open connections by app (`Get-NetTCPConnection` plus process names).
- Live per-app bandwidth is hard to get from a simple command, so open
  Resource Monitor's Network tab (`resmon`) and point the user to it.
- Read-only. FMOS does not end processes in the first version.

Built (waiting for a check on Windows):

- Network > What is using the network (read-only, no admin): one fixed
  PowerShell script. Per program (grouped by name, with its description
  when Windows shares it): established TCP connections to the internet and
  to the local network, and open UDP ports (games, calls, streaming).
  Loopback (127.x, ::1) is left out; UDP on 0.0.0.0 or :: counts.
- Network > Resource Monitor is a link entry that opens
  `System32\resmon.exe` (it cannot pick a tab, so it starts on Overview)
  and says where the Network tab is and to sort by
  "Total (B/sec)". On an admin account, Windows starts it as Administrator
  without a prompt.
- The Network menu now has two headings: Connection (overview, details)
  and Devices and programs (devices, what is using the network, Resource
  Monitor).
- Tested here: real screens and log (under a second), and Resource Monitor
  opening (screenshot). Not yet run: a game or call running (UDP counts),
  a standard (non-admin) account opening Resource Monitor, and whether the
  "Total (B/sec)" column name matches Resource Monitor's Network tab.

## Version 0.1.7: Gaming (Windows)

### 33. [ ] Gaming menu: check and optimize settings for gaming

Do not start until 0.1.6 is released.

Why: the owner saw that Ethernet adapters and USB ports can go into
power-saving modes that may cause lag, and wants one place in FMOS to look at
such settings, change them, or learn how to change them by hand.

A new main menu section, **Gaming**, Windows only for now ("Not available on
... yet" elsewhere):

- **Check gaming settings** (read-only): each setting, what it is now, what
  FMOS recommends, and why.
- **Optimize for gaming**: tick what to change, then the review screen and
  **Y**. Needs Administrator. Save the old values before changing anything,
  and read each setting again afterwards to confirm it changed.
- **Undo gaming changes**: puts the saved values back.
- **Step-by-step instructions**, with what to click and what to pick, for
  anything FMOS cannot change safely or this PC does not offer.

Ethernet adapter settings (Device Manager > Network adapters > the adapter >
Advanced). The owner's adapter lists all of these; other adapters have fewer
or use other names:

| Setting | What it does | Recommendation |
| --- | --- | --- |
| Energy-Efficient Ethernet | Lets the link rest when idle to save power | Turn off |
| Advanced EEE | More of the same power saving | Turn off |
| Green Ethernet | Saves power based on the cable and link | Turn off |
| Gigabit Lite | Realtek power saving on gigabit links | Turn off |
| EEE Max Support Speed | Fastest link speed that may use EEE | Leave; no effect with EEE off |
| ARP Offload, NS Offload | Answers simple network requests while asleep | Leave on |
| Flow Control | Pauses traffic when a device cannot keep up | Leave at default |
| Interrupt Moderation | Groups packets so the processor is interrupted less | Leave on |
| IPv4 Checksum Offload | The adapter checks packets, not the processor | Leave on |
| Large Send Offload v2 (IPv4, IPv6) | The adapter splits large sends | Leave on |
| Jumbo Frame | Larger packets, which need support on the whole network | Leave off |
| Network Address | Replaces the adapter's MAC address | Leave empty |

- FMOS changes only the four "Turn off" settings.
- Read with `Get-NetAdapterAdvancedProperty`, change with
  `Set-NetAdapterAdvancedProperty`. Match on `RegistryKeyword`, not on the
  display name, which depends on the driver and language. Only offer settings
  this adapter has, and only values its driver lists as valid.
- Changing one restarts the adapter, so the internet drops for a few seconds.
  The review screen must say so.

USB sleep (USB selective suspend):

- It is a Windows power plan setting that lets idle USB devices sleep. Turning
  it off can help when a mouse, headset, or controller cuts out or is slow to
  wake.
- Change it with `powercfg` for the current power plan, and only for "plugged
  in", so laptops keep their battery life. Some PCs hide this setting; then
  show the instructions.

Also check, with instructions first (decide later whether FMOS changes them):

- Monitor refresh rate: a 144 Hz monitor left at 60 Hz is common, and fixing
  it is easier to notice than anything above.
- Windows power mode, and Game Mode.

Rules:

- Be honest about the effect. The power-saving settings mostly help with
  dropouts and random spikes on adapters or routers that handle them badly;
  most people will not feel a difference, and none of them raise FPS.
- Never turn off security features or Windows services, and no registry
  "FPS boost" packs.

Before building, get the real names and values from the owner's PC with these
read-only PowerShell commands. Never commit the output:

```powershell
Get-NetAdapter -Physical | Get-NetAdapterAdvancedProperty | Format-Table DisplayName, DisplayValue, RegistryKeyword, RegistryValue -AutoSize
powercfg /query SCHEME_CURRENT 2a737441-1930-4402-8d77-b2bebba308a3
```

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
- On a PC with a device problem (a yellow mark in Device Manager): Tools >
  Check drivers lists it with the right meaning (step 18 only tested that
  with made-up devices).
- Virus scans (step 19): a real detection (the harmless EICAR test file)
  shows as quarantined in the results; with another antivirus in charge the
  scan stops after its first step; and whether Quick virus scan works without
  Administrator (it is marked as needing it, in case the definitions update
  does).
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
