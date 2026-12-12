# Safety

FMOS helps people fix their computers. It must never make things worse.

> If a command could make the system worse, FMOS explains it before running it.

FMOS should be helpful, safe, clear, and honest about what it can and cannot
fix. It is not a one-click disaster button.

## Never automatic

Never run anything automatically that could lose data, destabilize the system,
or make a major configuration change. Be extra careful with:

- `chkdsk /f`, `chkdsk /r`, `fsck` (never on a mounted filesystem)
- Disk formatting and partition changes (`diskpart`, `diskutil`, `parted`)
- Registry edits, service disabling, firewall changes, boot configuration
- Driver removal, app uninstallers, package removal (`apt remove`, `autoremove`)
- User account changes, Windows Update resets, bulk file deletion
- Anything run with `sudo`
- Network scanning (only on networks the user owns)

A risky action needs a clear explanation, a confirmation step, logging, and a
safer alternative when there is one. Do not hide risky behavior behind a
simple menu item. Do not translate commands between operating systems
blindly: `chkdsk` and `fsck` are not equal in risk, and macOS has no SFC.

Out of scope entirely: automatic registry cleaning, browser profile resets,
forced restarts, silent updates, background services, telemetry, and remote
control.

Monitor PC records only while its screen is open: no background service or
scheduled task. It only reads processes (it never ends, suspends, or changes
one), and its request to keep the PC awake ends when it stops or FMOS closes.

## Running commands

- Run actions through `internal/runner`, which only accepts a program's full
  path. Use `os/exec` with a fixed program and a separate argument list.
  Never build a shell string, and never pass user input through `cmd /c` or
  `sh -c`.
- Prefer trusted system paths (System32 under `%SystemRoot%`) over `PATH`.
  The exception is tools the user installs themselves, whose folder varies
  (`fastfetch` from Homebrew or apt, `xdg-open` on Linux): FMOS finds those on
  `PATH`, and only for read-only work such as the System panel or opening a
  folder.
- winget is not in System32: Windows keeps it as an "app alias" at
  `%LOCALAPPDATA%\Microsoft\WindowsApps\winget.exe`, which starts the
  real winget from the App Installer app. FMOS runs it by that full path,
  never through `PATH`.
- Use PowerShell only when no simpler tool exists, with `-NoProfile
  -NonInteractive` and fixed script text.
- If a tool is missing, say which tool and how to get it. Extra tools
  (fastfetch, Speedtest CLI, nethogs) are installed only through the official
  package manager, and only after the user confirms.
- Software installs use `winget` (Windows), Homebrew (macOS), or `apt`
  (Debian-based Linux). Show what will be installed and the exact command
  first. Let users choose; never update everything by default. Never install
  executables from unknown sources or bundle extras.
- winget installs and updates use only the `winget` source, `--id <ID>
  --exact`, and never `--all`. They run silently (`--silent`), and FMOS
  accepts the license terms for the user (`--accept-package-agreements`),
  because winget would otherwise wait for a typed answer nobody can give.
  The review screen says so plainly, and asks to close apps before updating
  them.
- Microsoft Defender scans run only when Defender is the antivirus in
  charge. FMOS never overrides another antivirus app and never changes
  Defender's settings (real-time protection, exclusions). Defender decides
  what to do with a threat, by its own settings, so scans count as
  system-changing.
- Apps that are not in winget, such as the graphics card makers' apps, are
  never downloaded by FMOS: it opens the maker's official page in the
  browser, from a fixed address in its own code.

## Confirming and stopping

- System-changing actions: explanation, confirmation, run with progress,
  summary. The review screen is the confirmation and needs **Y**, never
  Enter, so a repeated key press cannot start anything.
- Read-only actions may be stopped with Esc. System-changing actions cannot be
  stopped from FMOS, so a repair is never cut off halfway.
- FMOS cannot quit while an action or an update is running, so everything
  finishes and is logged.
- Refuse system-changing actions when logs cannot be saved.
- Never restart the computer automatically.

## Repair commands

For any repair command, on any OS: explain what it does, whether it needs
admin, whether a restart may be needed, capture and log the output, and report
success, failure, or partial completion clearly. Never claim the OS is fixed
without evidence. Exit code 0 is not proof (DISM says "completed
successfully" either way), so use `Findings`.

## Admin and root

- Detect admin (`platform.IsAdmin`). If an action needs it, say so plainly.
- Windows cannot raise a running program to Administrator. FMOS offers
  "Restart FMOS as Administrator" (`ShellExecute` with `runas`), which shows
  the UAC prompt once, only when the user chooses it. The new copy opens on
  the same review screen (`--open <id>`) and still waits for Y.
- If the user picks "No" on the prompt, keep running, say what will not work,
  and never ask again on its own.
- Never make FMOS always start as Administrator (no `requireAdministrator`
  manifest): most features do not need it, a prompt on every launch teaches
  people to click Yes blindly, and on standard accounts it runs as the wrong
  user.
- The Administrator copy does not accept a log folder from the normal copy;
  an admin program should not trust paths handed to it. On a standard
  account, the admin copy therefore logs to the admin account's folder.
- App installs do not need an Administrator FMOS; winget asks for admin
  itself when an installer needs it.
- macOS and Linux do not relaunch. Root-only commands run through `sudo` with
  the terminal handed over (`tea.ExecProcess`). FMOS never asks for or stores
  passwords.

## Privacy and network

FMOS uses the network only for update checks and features the user picks.
Never send logs or system information anywhere automatically; sharing logs is
always the user's choice. Never commit passwords, keys, tokens, `.env` files,
personal files, or user logs.
