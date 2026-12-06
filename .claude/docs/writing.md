# Writing: screens, errors, and documentation

FMOS talks like a helpful tech friend. Most users are not technical.

## On screen

- Keyboard first: arrows, `w`/`s`, or `j`/`k` to move, Enter to select, Esc
  to go back, `q` to quit. Key hints at the bottom.
- Readable in Windows Terminal and the old console window. Never rely on
  color alone (use `[OK]`, `[!!]`, `[--]` and words too).
- Handle small windows: stack the panels when there is not enough width.
- Show elapsed time for long tasks. No fake percentages. Useful progress, not
  spam.
- When something finishes, summarize what happened.
- `fmos` with no arguments opens the TUI. The CLI is only `--help`,
  `--version`, and `--open <id>`. No scripting subcommands until needed.

Tone:

```text
Checking Windows system files...
This may take a while. Do not close this window.
```

```text
SFC completed successfully.
Windows did not report any integrity violations.
The details are in this session's log (Logs > Open logs folder).
```

Plain English, not raw tool output:

| Instead of | Say |
| --- | --- |
| `DISM exited with code 0.` | `DISM finished successfully. Windows did not report a repair failure.` |
| `Access denied.` | `This action needs administrator permissions. Try running FMOS as Administrator.` |
| `Something went wrong.` | What failed, why it may have failed, what to try next, and where the log is. |

Example error:

```text
DISM could not complete the repair. This may happen if Windows Update is
unavailable or the component store is damaged. The full output is in this
session's log (Logs > Open logs folder).
```

## Documentation

- User documentation lives in `README.md`. The website (`docs/`) is one
  simple page, plain HTML and CSS with no framework or build step. Its only
  scripts are in `index.html`: one picks the right download, and one handles
  light and dark mode (dark by default, the browser's setting if it has one,
  and a button that remembers the visitor's choice).
- The website stays short: the download, a picture of FMOS, what it does, and
  getting started. Longer answers (warnings, Mac steps, Administrator,
  updates, logs, removing FMOS) live in the README, which the site links to
  as its guide.
- When install or update steps change, update the README, and the website's
  "Getting started" if the short version changes too.
- The website's picture of FMOS is the real main screen at 120x30 with
  example PC details, rendered from the code. Update it when the main screen
  changes noticeably. Never show real details from anyone's PC.
- Keep the README short and general. A new feature gets one row in the
  "What FMOS can do" table (what it does, which systems), plus a sentence in
  "Using FMOS" only if users need to know when to pick it. Admin, risks, and
  the exact command are shown on FMOS's own screens, so the README does not
  repeat them per feature.
- Keep commands copy-pasteable. Prefer PowerShell examples; use Bash only for
  macOS, Linux, or Unix development topics.

## Reporting back after a coding task

Summarize what changed, why, how to run it, how to build and verify it, and
any warnings or limitations. If the safest path was an assumption, say so.
