# Architecture

How FMOS fits together. What is built so far is in `done.md`, and what comes
next is in `todo.md`.

## The idea

FMOS is a menu of tools that already exist (`sfc`, `DISM`, `winget`,
Microsoft Defender, `fastfetch`). It runs them, shows the results clearly,
logs what happened, and explains it in plain English. It does not reimplement
them.

```text
┌─ Menu ──────┐ ┌─ System ──────────────────────┐
│ > OS Repair │ │ OS:     Windows 11 Home 24H2  │   (mascot: skull,
│   Tools     │ │ CPU:    ...                   │    devil, cow,
│   Network   │ │ GPU:    ...                   │    or none, with
│   Logs      │ │ RAM:    9.8 GB used of 16 GB  │    a speech bubble)
│   Updates   │ │ Disk:   312 GB free of 476 GB │
│   Mascot    │ │ Admin:  No                    │
│   Quit      │ │                               │
└─────────────┘ └───────────────────────────────┘
 ↑↓ move   enter select   q quit
```

Menu sections: **OS Repair** (DISM/SFC scan and fix, drive health, CHKDSK
scan), **Tools** (install and update apps with winget, Store app updates, the
Windows Update and optional updates, driver checks, the graphics card app,
Microsoft Defender status and scans, Monitor PC), **Network** (connection overview, network details, devices on the
network, programs using it, Resource Monitor, a lag check, a link to a speed test), **Logs** (open the logs
folder, delete old logs), **Updates** (check for and install a newer FMOS),
**Mascot** (pick the mascot, turn the intro on or off).

## Folders

```text
cmd/fmos/           main: opens the TUI, handles --help, --version, --open <id>
internal/
  tui/              Bubble Tea screens: menu, section, review, task, pick, monitor, updates, logs, mascot, intro
  sysinfo/          System panel data (PowerShell query on Windows, fastfetch elsewhere)
  actions/          What FMOS can run, one list per OS (actions_windows.go, ...)
  runner/           Runs a program by full path, streams output, reports how it ended
  monitor/          Monitor PC: samples running processes, writes the CSV, keeps the totals
  update/           Checks GitHub for a newer release, installs it when asked
  logging/          One session log per run, in the user's app-data folder
  settings/         The few saved choices (the mascot), in settings.json
  platform/         Admin detection, restart as Administrator, opening folders
docs/               GitHub Pages website only: one page (index.html, style.css)
scripts/            release.sh and release.ps1
.claude/            AI instructions: docs/ (reference) and skills/ (workflows)
build/              ignored: build/dev/ and build/release/vX.Y.Z/
```

Create a new package only when a feature needs it.

## Actions

Everything FMOS can run is an `actions.Action` in `internal/actions/`
(`actions.go` holds the types, `actions_<os>.go` the list). It is a plain
list of structs, not a plugin system.

- An action has an `ID` (stable, used by `fmos --open <id>`), a `Section`, a
  `Name`, a plain-English `Description`, and flags: `NeedsAdmin`,
  `ChangesSystem`, `MayNeedRestart`, `NeedsInternet`.
- It runs one or more `Steps` in order. Each step is a program (full path) and
  its arguments, and is its own section in the log.
- A step can list `Findings`: sentences its program prints (or exit codes,
  which work in every Windows language), what they mean, and whether that
  is good. FMOS uses them for the overall verdict
  (`AllGood` / `NotAllGood`). Output FMOS cannot explain is never called good.
- A step whose output is its result can have an `Explain` function instead. It
  turns the finished program's output into plain-English lines, which are added
  to the output on screen and in the log (`latency.go`).
- A read-only action runs every step. A system-changing action stops at the
  first step without a good result (`ContinueAfter`), because later steps
  depend on it, unless that step is marked `KeepGoing` (a virus definitions
  update before a scan: the scan still runs with the old definitions). Skipped steps are shown and logged as "Not run".
- `NeedsReview`: system-changing actions, and admin actions when FMOS is not
  admin, go through the review screen first. Other actions start right away.
- Two kinds of menu entry open a screen first instead of running: `Picker`
  (tick what to work on, such as which apps to install, then review) and
  `WebPages` (official web pages to open in the browser, such as the
  graphics card app's download page; it runs nothing, so it has no review).
- A `Link` entry runs nothing either: choosing it opens one fixed address in
  its default app (such as the Microsoft Store's updates page) and notes it
  in the log.

## Screens and flow

`internal/tui/tui.go` holds the model and the screens: menu, section, review
(`review.go`), task (`task.go`), pick (`picker.go`, such as which apps to
install), pages (`pages.go`, web pages to open), Monitor PC (`monitor.go`),
and updates (`updates.go`). The Logs screen is in `logs.go`, the
mascot and the Mascot screen in `mascot.go` (its art in `mascot_art.go`), and
the opening animation in `intro.go`. Drawing is in `view.go`, the menu list
in `menu.go`, and the shared pieces (colors, boxes, tags, the scrollbar, key
hints) in `layout.go`. Every screen fits the window: content that is taller
scrolls inside its box.

Running an action: review (explanation, one line per step, the letter **O**
to show each step's exact command, **Y** to confirm) → task screen
(live output, elapsed time, "Step N of M") → result (verdict plus one
`[OK]`/`[!!]`/`[--]` line per step; `o` shows the raw output).

Long work runs in a `tea.Cmd` in the background. The menu never waits for the
system panel, the update check, or an action.

## Runner

`runner.Run` takes a full program path and argument list (never a shell
string, never a PATH search) and reports the outcome: finished, failed (with
exit code), not found, could not start, or stopped. It decodes UTF-16 output
(SFC writes it) and redraws progress lines in place (both `\r` styles DISM
and SFC use). On Windows, programs run in their own hidden console, so closing
FMOS or Ctrl+C does not interrupt them.

Language: FMOS adds `/English` to DISM so its `Findings` work on any Windows
language. SFC has no such option, so on non-English Windows FMOS says it could
not tell what SFC found. Other tools print in the console's code page, so
non-English characters may look wrong until that is decoded too.

## Logs

One file per session, `fmos-YYYY-MM-DD_HH-MM-SS.txt`, in the user's app-data
folder, wherever the FMOS program is:

| System | Logs folder |
| --- | --- |
| Windows | `%LOCALAPPDATA%\FMOS\logs` |
| macOS | `~/Library/Logs/FMOS` |
| Linux | `$XDG_STATE_HOME/fmos/logs` (usually `~/.local/state/fmos/logs`) |

Each session logs the date, FMOS version, OS, admin status, and System panel
details. Each action step logs the exact command, admin status, start time,
duration, exit code, outcome, a "Result:" line, errors, and the full output.
The session ends with a summary of what was run. Logs never go anywhere else,
and never inside the repository. Users reach them through Logs > Open logs
folder, so messages point there instead of to a path. If logs cannot be saved,
FMOS keeps running with a warning but refuses system-changing actions.

Logs > Delete old logs deletes earlier sessions' logs after the user presses
**Y** (never Enter). It only touches FMOS's own `fmos-*.txt` logs and
`fmos-monitor-*.csv` Monitor PC recordings in the logs folder, always keeps
the current session's log and recordings, and notes the deletion in that log.
A log another FMOS window has open is left and reported.
