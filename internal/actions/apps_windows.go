package actions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/GioMonci/FMOS/internal/runner"
)

// Apps lists the apps FMOS offers to install, in display order. Each ID was
// checked in winget's own catalog, from the app's real publisher.
func Apps() []App {
	return []App{
		{Name: "Firefox", ID: "Mozilla.Firefox", Category: "Browsers", Description: "Mozilla's web browser."},
		{Name: "Chrome", ID: "Google.Chrome", Category: "Browsers", Description: "Google's web browser."},
		{Name: "Discord", ID: "Discord.Discord", Category: "Chat", Description: "Voice, video, and text chat."},
		{Name: "Steam", ID: "Valve.Steam", Category: "Games", Description: "Valve's game store and launcher."},
		{Name: "VS Code", ID: "Microsoft.VisualStudioCode", Category: "Developer tools", Description: "Microsoft's code editor."},
		{Name: "Git", ID: "Git.Git", Category: "Developer tools", Description: "Keeps track of changes to code."},
		{Name: "7-Zip", ID: "7zip.7zip", Category: "Files and media", Description: "Opens and makes .zip, .7z, and other archives."},
		{Name: "VLC", ID: "VideoLAN.VLC", Category: "Files and media", Description: "Plays almost any video or music file."},
	}
}

// installAppsEntry is the "Install apps" menu entry. Choosing it opens a
// screen to pick apps; InstallAction then builds the real steps.
func installAppsEntry() Action {
	return Action{
		ID:      InstallAppsID,
		Section: "tools",
		Group:   "Apps",
		Name:    "Install apps",
		Description: "Pick apps from a short list, such as Firefox, Discord, or VLC, and " +
			"install them with winget, Windows' own app installer. Needs internet. " +
			"You see exactly what will run before anything starts.",
		Picker: true,
		Steps: []Step{{
			Name:    "winget",
			Program: wingetPath(),
			Label:   "winget install --id <each app you pick> --exact --source winget --silent",
		}},
		ChangesSystem: true,
		NeedsInternet: true,
		Independent:   true,
		Notes: []string{
			"Installing means you accept each app's license terms. FMOS accepts them " +
				"for you (--accept-package-agreements), because winget would otherwise " +
				"stop and wait for a typed answer.",
			"Apps install silently, without setup windows. Windows may still ask for " +
				"permission for some of them.",
		},
		AllGood: "Done. Every app you picked is installed.",
		NotAllGood: "Not every app was installed (see each one below). The others were " +
			"not affected. If one keeps failing, install it from its own website.",
	}
}

// InstallAction installs the picked apps, one step each.
func InstallAction(apps []App) Action {
	action := installAppsEntry()
	action.Picker = false
	action.Steps = nil
	for _, app := range apps {
		action.Steps = append(action.Steps, Step{
			Name:           app.Name,
			Program:        wingetPath(),
			Args:           wingetArgs("install", app.ID),
			Findings:       wingetInstallFindings(),
			ExitZeroIsGood: true,
		})
	}
	return action
}

// wingetNotInstalled is the exit code winget gives when it finds no
// installed package matching the ID (APPINSTALLER_CLI_ERROR_NO_APPLICATIONS_FOUND).
const wingetNotInstalled = 0x8A150014

// wingetCancelled is the exit code winget gave in a real run when the user
// chose No on an installer's Windows permission prompt.
const wingetCancelled = 0x8A15010C

// wingetInternalError is the exit code winget gives for an internal error
// (APPINSTALLER_CLI_ERROR_INTERNAL_ERROR), which it sometimes does when
// several copies run at once.
const wingetInternalError = 0x8A150001

// InstalledApps asks winget which of the apps are installed, and returns
// their IDs in lower case. It only reads.
//
// It asks about each app by its ID. One `winget list` for everything would
// be simpler, but winget sometimes matches an installed app to another
// catalog's entry in that full list (Firefox to its Microsoft Store entry,
// for one), and then leaves it out. Asked by ID, it finds it. The exit code
// decides, so this works in every Windows language.
//
// Two checks run at a time: more than that, and winget sometimes fails with
// an internal error. A check that fails that way is tried once more alone.
func InstalledApps(ctx context.Context, apps []App) (map[string]bool, error) {
	type answer struct {
		id     string
		result runner.Result
	}
	check := func(id string) runner.Result {
		command := runner.Command{
			Program: wingetPath(),
			Args: []string{"list", "--id", id, "--exact", "--source", "winget",
				"--accept-source-agreements", "--disable-interactivity"},
		}
		return runner.Run(ctx, command, func(string, bool) {})
	}

	answers := make(chan answer, len(apps))
	slots := make(chan struct{}, 2)
	for _, app := range apps {
		go func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			answers <- answer{id: app.ID, result: check(app.ID)}
		}()
	}

	installed := map[string]bool{}
	var firstErr error
	for range apps {
		a := <-answers
		if a.result.Outcome == runner.Failed && uint32(a.result.ExitCode) == wingetInternalError {
			a.result = check(a.id)
		}
		switch {
		case a.result.Outcome == runner.NotFound:
			firstErr = ErrNoPackageManager
		case a.result.Outcome == runner.Finished:
			installed[strings.ToLower(a.id)] = true
		case a.result.Outcome == runner.Failed && uint32(a.result.ExitCode) == wingetNotInstalled:
			// not installed
		case firstErr == nil && a.result.Outcome == runner.Failed:
			firstErr = fmt.Errorf("winget could not check %s (exit code %d)", a.id, a.result.ExitCode)
		case firstErr == nil:
			firstErr = a.result.Err
		}
	}
	if errors.Is(firstErr, ErrNoPackageManager) {
		return nil, firstErr
	}
	return installed, firstErr
}

// AppInstallerStorePage is the Microsoft Store page for App Installer, the
// app that includes winget.
const AppInstallerStorePage = "ms-windows-store://pdp/?productid=9NBLGGH4NNS1"

// wingetPath is where Windows keeps winget: an "app alias" in the user's
// own WindowsApps folder, which starts the real winget from the App
// Installer app. It is not in System32. If the folder is unknown, it
// returns only the name, which the runner reports as "not found".
func wingetPath() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return "winget.exe"
	}
	return filepath.Join(localAppData, "Microsoft", "WindowsApps", "winget.exe")
}

// wingetArgs are the arguments for installing or upgrading one app. --exact
// matches the ID exactly, --source winget uses only winget's own catalog,
// --silent hides setup windows, and the two --accept flags and
// --disable-interactivity stop winget from waiting for answers nobody can
// type, because FMOS runs it without a keyboard.
func wingetArgs(verb, id string) []string {
	return []string{verb, "--id", id, "--exact", "--source", "winget", "--silent",
		"--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity"}
}

// wingetInstallFindings explains what `winget install` printed. Failures
// come first. These are winget's English messages; on other languages none
// match, and the exit code decides (ExitZeroIsGood).
func wingetInstallFindings() []Finding {
	return []Finding{
		{
			// Seen in a real run: the user chose No on the installer's
			// Windows permission prompt (the installer's own code is 1602).
			Phrase:   "You cancelled the installation",
			ExitCode: wingetCancelled,
			Meaning: "Not installed, because Windows asked for permission and the answer " +
				"was No. Nothing was changed. To install it, run this again and choose Yes.",
		},
		{
			Phrase:  "No package found matching input criteria",
			Meaning: "winget could not find this app in its catalog. Check your internet connection and try again.",
		},
		{
			Phrase: "Failed when searching source",
			Meaning: "winget could not reach its app catalog. Check your internet connection " +
				"and try again.",
		},
		{
			Phrase: "Installer failed with exit code",
			Meaning: "The app's own installer failed. Try again later, or install it from " +
				"the app's website. The details are in this session's log.",
		},
		{Phrase: "Successfully installed", Meaning: "Installed.", Good: true},
		{Phrase: "Found an existing package already installed", Meaning: "It was already installed.", Good: true},
	}
}
