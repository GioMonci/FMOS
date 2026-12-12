# Testing before handing a step over

Compiling is not verifying, and only the user marks a step verified. Before
handing a finished step to the user, test it on the Windows machine as far as
an AI tool can, so the user's own check catches less. Then still give the user
a short checklist to try by hand.

## How

1. Run the [check](../skills/check/SKILL.md) workflow first.
2. Drive the screens from code: a temporary `_test.go` file in `internal/tui`
   (it must be in that package to reach the model). Create the model with
   `newModel`, set `intro` to nil and the size to 120x30, press keys with
   `handleKey`, and check `render()` with the color codes stripped: the text,
   the key hints, and any notes. Log the rendered screens, so they can be read.
3. Check the session log: start one with `logging.Start`, pass it in
   `Options.Log`, close it, and read the file for the lines the step writes.
4. When the step opens something outside the terminal (a browser page, the
   Microsoft Store, a settings page), take a screenshot and look at it. On
   Windows, PowerShell can save one with `System.Drawing`
   (`Graphics.CopyFromScreen`). A screenshot shows what code cannot, such as
   the name of the button to click.
5. Clean up: delete the temporary test, any log it made, and the screenshot.
   Never commit them. Screenshots show the user's desktop, so they are never
   kept.

## Ask first

Ask the user before any test that changes their computer, and wait for a yes:

- Installing, updating, or downloading anything (winget, the Microsoft
  Store, drivers). A test is not a reason to put an app on someone's PC.
- Microsoft Defender scans, which can quarantine or remove files.
- Repairs, and anything else marked `ChangesSystem`.
- Deleting files, including old logs.

Say exactly what would happen, such as "install 7-Zip with winget". Without
a yes, test the flow up to the review screen and stop before **Y**.

These need no permission: driving the screens, reading logs, opening a page,
and taking a screenshot to check it.

## What to tell the user

Say what was tested and how, what it found, and what is left for them:
anything that needs another machine (such as Windows 10), real key presses
in a real terminal, and whether the text reads well.
