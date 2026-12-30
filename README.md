# FMOS: Fix My OS

**Website and download:** <https://giomonci.github.io/FMOS/>

FMOS is a simple terminal app that puts common computer repair and
troubleshooting tools in one menu, with plain-English explanations. It runs
the tools your computer already has (such as SFC, DISM, and CHKDSK), explains
what they found, and keeps a log you can send to someone helping you.

- **Windows first.** Some features also work on macOS and Debian-based Linux.
- **Safe by design.** Nothing that changes your computer runs without your OK.
- **Free and open source** under the GPL-3.0 license.

> **Early development.** See the [roadmap](todo.md) for what comes next.

## What FMOS can do

| Feature | What it does | Systems |
| --- | --- | --- |
| **System panel** | Shows your OS, CPU, GPU, RAM, disk space, and more | All (macOS and Linux need [fastfetch](https://github.com/fastfetch-cli/fastfetch)) |
| **OS Repair > Scan Windows for damage** | Checks Windows' files for damage (DISM and SFC). Changes nothing | Windows |
| **OS Repair > Fix Windows files** | Repairs damaged Windows files (DISM, then SFC). Needs internet | Windows |
| **OS Repair > Check drive health** | Asks your drives whether they report a hardware problem | Windows |
| **OS Repair > Scan drive C: for errors** | Checks the Windows drive for file system errors (CHKDSK, read-only) | Windows |
| **Tools > Install apps** | Pick apps (Firefox, Chrome, Discord, Steam, VS Code, Git, 7-Zip, VLC) and install them with winget. You review the exact commands and press Y; installs run silently and accept each app's license terms | Windows |
| **Tools > Update apps** | Lists the apps winget can update and updates the ones you tick. Nothing is ticked for you, and FMOS never updates everything at once | Windows |
| **Tools > Update Store apps** | Opens the Microsoft Store's updates page, where apps from the Store (Photos, Calculator, many games) update. FMOS itself installs nothing | Windows |
| **Tools > Check drivers** | Lists devices Windows reports a problem with, such as a missing driver, and shows your graphics drivers' versions and dates. Changes nothing | Windows |
| **Tools > Windows Update** | Opens Windows Update in Settings, where Windows installs its own updates. FMOS itself installs nothing | Windows |
| **Tools > Optional updates** | Opens Windows Update's optional updates page: extra drivers and preview updates Windows does not install by itself. FMOS itself installs nothing | Windows |
| **Tools > Graphics card app** | Finds who made your graphics card and opens the official download page for its app (NVIDIA App, AMD Software: Adrenalin Edition, or Intel Driver & Support Assistant). FMOS itself downloads nothing | Windows |
| **Tools > Check virus protection** | Shows whether Microsoft Defender or another antivirus app protects your PC, how old its virus definitions are, and when it last scanned. Changes nothing | Windows |
| **Tools > Quick virus scan / Full virus scan** | Updates Microsoft Defender's virus definitions, scans with Defender, and reports what it found and anything it did not remove. Defender may quarantine or remove threats, by its own settings. Never runs when another antivirus app is in charge | Windows |
| **Tools > Monitor PC** | Records which programs use your processor, graphics card, memory, and disk every 5 seconds while its screen is open, including while you are away (such as overnight), then shows the busiest ones as text charts with their location and digital signature. Saves every sample as a CSV for Excel. Needs Administrator, so it sees every process. Keeps the PC from sleeping on its own while it records. Changes nothing | Windows |
| **Network > Connection overview** | Explains how your PC is connected: Wi-Fi or cable, Wi-Fi signal and band, link speed, IP address, router, DNS, and whether Windows can reach the internet. Changes nothing | Windows |
| **Network > Show network details** | Lists your network adapters and addresses | All |
| **Network > Why am I lagging?** | Pings your router and a public server (1.1.1.1 or 8.8.8.8), then explains whether lag comes from your own Wi-Fi or cable, or from past your router. Changes nothing | Windows |
| **Network > Internet speed test** | Opens fast.com, a free speed test, in your browser | Windows |
| **Network > Devices on your network** | Lists the devices your PC has talked to recently (router, printers, other PCs), from the list Windows already keeps. Does not scan your network | Windows |
| **Network > What is using the network** | Lists the programs with network connections open right now, to the internet or your local network. Changes nothing | Windows |
| **Network > Resource Monitor** | Opens Windows' Resource Monitor, whose Network tab shows how much each program sends and receives, live | Windows |
| **Logs** | Saves a log of every session, and deletes old ones when you ask | All |
| **Updates** | Checks for a new FMOS version and installs it when you choose | All (Linux: check only) |
| **Mascot** | A talking, blinking mascot on the main screen (a skull, a devil, or a cow) that shares PC tips and how your scans went, and a short intro when FMOS opens (any key skips it). Pick one, or turn either off, in the Mascot menu | All |

## Getting FMOS

FMOS is a single program file with no installer. The
[FMOS website](https://giomonci.github.io/FMOS/) picks the right download for
your computer and has a short version of these steps.

### 1. Download the right file

| Download | For |
| --- | --- |
| [fmos-x64.exe](https://github.com/GioMonci/FMOS/releases/latest/download/fmos-x64.exe) | Windows on Intel or AMD (almost all PCs) |
| [fmos-arm64.exe](https://github.com/GioMonci/FMOS/releases/latest/download/fmos-arm64.exe) | Windows on ARM (for example, Snapdragon laptops) |
| [fmos-macos](https://github.com/GioMonci/FMOS/releases/latest/download/fmos-macos) | macOS on Apple Silicon (M1 and newer) |

Not sure? Open **Settings > System > About** and look at **System type**.
**Only download FMOS from these links**, so you know the warnings below are
safe to get past.

### 2. Get past the warnings

FMOS is new and not code-signed yet, so Windows warns about it. That does not
mean anything harmful was found.

- **Browser says the file "isn't commonly downloaded":** in the downloads
  list, choose **Keep** (in Edge: **...** > **Keep** > **Show more** > **Keep
  anyway**).
- **"Windows protected your PC" when you open it:** click **More info**, check
  that it says **App: fmos-x64.exe**, then click **Run anyway**.
- **"Smart App Control blocked"**: FMOS cannot run on that PC yet. Do not turn
  Smart App Control off; tell the person who shared FMOS with you.

Keep the file in your own folder, such as Downloads or the Desktop, not in
`C:\Program Files` (FMOS could not update itself there). To open it from the
Desktop while it stays in Downloads, right-click it and choose **Send to >
Desktop (create shortcut)** (on Windows 11, under **Show more options**).

### 3. Administrator permissions

Some repairs and scans need Administrator permissions. Their review screen
offers to restart FMOS as Administrator, only if you press **Y**. Windows then
asks "Do you want to allow this app from an unknown publisher to make changes
to your device?":

- **Yes:** FMOS reopens as Administrator on the same screen. Nothing runs
  until you press Y again.
- **No:** FMOS keeps running and tells you what it could not do.

### On a Mac

If macOS says it could not verify "fmos-macos", click **Done**, then in Terminal:

```bash
cd ~/Downloads
chmod +x fmos-macos && xattr -c fmos-macos   # allow it to run
./fmos-macos
```

## Using FMOS

Double-click the file (on macOS or Linux, run it from a terminal):

```text
FMOS (Fix My OS)  version 0.1.4                                                                      Admin: No · 1:51 PM
────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────
┌──────────────────────┐ ┌──────────────────────────────────────────────────────────┐
│ Menu                 │ │ System                                                   │           _,.---,---.,_
│                      │ │                                                          │       ,;~'             '~;,
│ > OS Repair          │ │ OS:     Windows 11 Home 24H2                             │     ,;                     ;,
│   Tools              │ │ CPU:    Intel Core i5-12400                              │    ;                         ;
│   Network            │ │ GPU:    NVIDIA GeForce RTX 3060                          │   ,'                         ',
│   Logs               │ │ RAM:    9.8 GB used of 16.0 GB                           │  ,;                           ;,
│   Updates            │ │ Disk:   312.4 GB free of 476.3 GB (C:)                   │  ; ;      .           .      ; |
│   Mascot             │ │ Uptime: 3 hours, 12 minutes                              │  | ;   ______       ______   ; |
│   Quit               │ │ User:   you                                              │  |  '/~"     ~" . "~     "~\'  |
│                      │ │ Admin:  No                                               │  |  ~  ,-~~~^~, | ,~^~~~-,  ~  |
│ Check and repair     │ │                                                          │   |   |    o   }:{   o    |   |
│ system files and     │ │ ┌───────────────────────────────────────────────────┐    │   |   l       / | \       !   |
│ disks.               │ │ │ Hi! Pick something from the menu, and I'll        ├─── │   .~  (__,.--" .^. "--.,__)  ~.
│                      │ │ │ explain what it does before anything runs.        │    │   |    ----;' / | \ `;----    |
│                      │ │ └───────────────────────────────────────────────────┘    │    \__.       \/^\/       .__/
│                      │ │                                                          │     V| \                 / |V
│                      │ │                                                          │      | |T~\___!___!___/~T| |
│                      │ │                                                          │      | |`IIII_I_I_I_IIII'| |
│                      │ │                                                          │      |  \,III I I I III,/  |
│                      │ │                                                          │       \   `~~~~~~~~~~'    /
│                      │ │                                                          │         \   .       .   /
│                      │ │                                                          │           \.    ^    ./
│                      │ │                                                          │             ^~~~^~~~^     -dcau
│                      │ │                                                          │
│                      │ │                                                          │
└──────────────────────┘ └──────────────────────────────────────────────────────────┘
 ↑↓  move    enter  select    q  quit
```

Use the arrow keys (or **W** and **S**) and **Enter**. **Esc** goes back, or
stops a check that only reads. **q** quits. The bottom line always shows the
keys you can use.

**How actions work:**

- **Checks** only read, start right away, and can be stopped with Esc.
- **Repairs** show a review screen first (what it does, each step, and
  whether it needs Administrator, internet, or a restart; the letter **O**
  shows the exact commands) and wait for
  **Y**. Once started, a repair cannot be stopped, so Windows is never left
  half-repaired.
- **Results:** one plain-English answer, then a line per step: **[OK]** fine,
  **[!!]** needs attention, **[--]** did not run. Press **O** to see what each
  program printed.

**Which OS Repair choice?** If Windows acts strangely or updates keep
failing, run **Scan Windows for damage**; if it finds damage, it tells you to
run **Fix Windows files**. If files are slow or go missing, run **Check drive
health**, then **Scan drive C: for errors**. FMOS never runs `chkdsk /f`
itself; if the scan finds errors, it explains what to do. If a drive reports
a problem, back up your files first.

## Updates, logs, and removing FMOS

- **Updates:** when a new version is out, the top line says **Update
  available**. Choose **Updates**, then **Update to ...**, and reopen FMOS.
  FMOS downloads only from this project's GitHub Releases and checks the file
  before using it. A leftover `.old` file is deleted the next time FMOS opens.
- **Logs:** every session is saved as a text file, such as
  `fmos-2026-10-22_13-45-10.txt`. To send one to someone helping you, choose
  **Logs > Open logs folder**, quit FMOS, and send the newest file. Logs
  include your user name, so only share them with people you trust. To clear
  out earlier sessions' logs and Monitor PC recordings, choose **Logs > Delete
  old logs** and press **Y**; the current session's log is kept.
- **Removing FMOS:** delete the FMOS file and its folder,
  `%LOCALAPPDATA%\FMOS` on Windows (logs and your mascot choice). On macOS
  delete `~/Library/Logs/FMOS` and `~/Library/Application Support/FMOS`; on
  Linux, `~/.local/state/fmos` and `~/.config/fmos`. FMOS adds nothing else
  to your computer.

## Safety and privacy

- FMOS changes your system only after you press **Y**, and only replaces its
  own file when you choose to update.
- It runs fixed, built-in tools by their full path, never through a command
  shell, and logs everything it runs.
- It goes online only to check for updates (sending just its version number)
  and when you run **Fix Windows files**, where Windows' own DISM downloads
  good copies of files from Windows Update. No tracking, and logs never leave
  your computer unless you send them.

## Building FMOS yourself

You need [Git](https://git-scm.com/) and [Go](https://go.dev/) 1.27 or newer.
Then:

```bash
git clone https://github.com/GioMonci/FMOS.git
cd FMOS
go run ./cmd/fmos                     # run it straight from the source
go build -o build/dev/ ./cmd/fmos     # or build a program file into build/dev
```

Release builds and the release steps are in [CONTRIBUTING.md](CONTRIBUTING.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

FMOS is licensed under the [GNU General Public License v3.0](LICENSE).

Mascot art: the skull is "Skull" by Daniel C Au (dcau), from the [ASCII Art Archive](https://www.asciiart.eu/mythology/skeletons), with its labels removed. The devil is untitled, by an unknown artist who signed it eViL, from the [ASCII Art Archive](https://www.asciiart.eu/mythology/devils). Their art is theirs, not covered by FMOS's license, and keeps their signatures. The cow was drawn for FMOS.
