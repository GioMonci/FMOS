// Package tui draws the FMOS terminal menu.
package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/GioMonci/FMOS/internal/actions"
	"github.com/GioMonci/FMOS/internal/logging"
	"github.com/GioMonci/FMOS/internal/platform"
	"github.com/GioMonci/FMOS/internal/settings"
	"github.com/GioMonci/FMOS/internal/sysinfo"
)

// Options are what FMOS opens its menu with.
type Options struct {
	Version    string
	Log        *logging.Session // this run's log, or nil when logs cannot be saved
	LogErr     error            // why logs cannot be saved, if they cannot
	OpenAction string           // ID of an action to open on its review screen, if any
}

// Run opens the FMOS menu and returns when the user quits. restartedAsAdmin
// is true when FMOS closed because a new copy opened as Administrator.
func Run(opts Options) (restartedAsAdmin bool, err error) {
	final, err := tea.NewProgram(newModel(opts)).Run()
	if m, ok := final.(model); ok {
		restartedAsAdmin = m.restartedAsAdmin
	}
	return restartedAsAdmin, err
}

// screen is the part of FMOS that is showing.
type screen int

const (
	menuScreen    screen = iota // the main menu
	sectionScreen               // one section: its actions, or a "Coming soon" note
	reviewScreen                // what an action will do, before the user confirms
	taskScreen                  // an action running, or its result
	pickScreen                  // ticking what an action should work on, such as which apps to install
	pagesScreen                 // official web pages to open, such as the graphics card app's
	monitorScreen               // Monitor PC: recording what uses the computer, then its results
)

// model holds everything FMOS needs to draw itself.
type model struct {
	version      string
	width        int // terminal width in columns
	height       int // terminal height in rows
	screen       screen
	cursor       int              // selected menu item
	actionCursor int              // selected action in the open section
	detailTop    int              // first line shown in a scrolled details or review box
	notice       string           // short message shown in the open section or review
	info         sysinfo.Info     // details shown in the System panel
	infoLoaded   bool             // false until the system details arrive
	log          *logging.Session // nil when logs cannot be saved
	logErr       error            // why logs cannot be saved, if they cannot
	review       actions.Action   // the action on the review screen
	showCommands bool             // the review screen shows each step's full command (letter O)
	task         *task            // the action running or last run, if any
	picker       *pickerState     // the pick screen, while it is open or behind its review
	pages        pagesState       // the pages screen, while it is open
	monitor      *monitorState    // Monitor PC, while it records or shows its results
	updates      updateState      // checking for and installing a newer FMOS
	mascot       mascotState      // the character under the System panel
	intro        *introState      // the opening animation while it plays, or nil
	skipIntro    bool             // the intro is turned off in the Mascot menu

	// confirmDeleteLogs is true while the Logs screen asks whether to delete
	// oldLogCount old logs.
	confirmDeleteLogs bool
	oldLogCount       int

	restartedAsAdmin bool // FMOS is closing because a new copy opened as Administrator
}

func newModel(opts Options) model {
	// 80x24 is a safe guess until the terminal reports its real size.
	saved, _ := settings.Load() // a missing or damaged file means the defaults
	m := model{
		version:   opts.Version,
		width:     80,
		height:    24,
		log:       opts.Log,
		logErr:    opts.LogErr,
		updates:   updateState{checking: true},
		mascot:    loadMascot(saved),
		skipIntro: saved.SkipIntro,
	}
	if action, ok := actions.Find(opts.OpenAction); ok {
		// FMOS reopened itself, for example as Administrator: no intro.
		if action.Monitor && !action.NeedsReview(platform.IsAdmin()) {
			// Monitor PC only reads, so as Administrator it starts recording
			// right away.
			// Init picks up the recording's updates.
			m.pointAt(action)
			m, _ = m.startMonitor(action)
			return m
		}
		return m.openReview(action)
	}
	if !m.skipIntro {
		m.intro = newIntro(m.version, m.mascot.art())
	}
	return m
}

// systemInfoMsg delivers the system details once they have been gathered.
type systemInfoMsg sysinfo.Info

// loadSystemInfo gathers system details in the background, so the menu
// opens right away even when Windows is slow to answer.
func loadSystemInfo() tea.Msg {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return systemInfoMsg(sysinfo.Gather(ctx))
}

func (m model) Init() tea.Cmd {
	cmds := []tea.Cmd{loadSystemInfo, checkForUpdates(m.version), cleanUpAfterUpdate, tickMascot(mascotTick)}
	if m.intro != nil {
		cmds = append(cmds, tickIntro())
	}
	if m.monitor != nil && !m.monitor.done {
		cmds = append(cmds, m.monitorCmds())
	}
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case systemInfoMsg:
		m.info = sysinfo.Info(msg)
		m.infoLoaded = true
		if m.log != nil {
			if err := m.log.LogSystemInfo(m.info); err != nil {
				m.logErr = err
			}
		}
	case outputLineMsg, stepStartedMsg, stepDoneMsg, taskDoneMsg, tickMsg:
		return m.updateTask(msg)
	case mascotTickMsg:
		return m.updateMascot()
	case monitorUpdateMsg, monitorTickMsg, signaturesMsg:
		return m.updateMonitor(msg)
	case pickerLoadedMsg:
		return m.updatePicker(msg), nil
	case introTickMsg:
		return m.updateIntro()
	case updateCheckedMsg, updateInstalledMsg, cleanUpMsg:
		return m.updateUpdates(msg)
	case tea.KeyPressMsg:
		if m.intro != nil {
			m.intro = nil // any key skips the intro
			return m, nil
		}
		return m.handleKey(msg.String())
	}
	return m, nil
}

// handleKey passes a key press to the screen that is showing.
func (m model) handleKey(key string) (tea.Model, tea.Cmd) {
	// Quitting while an update swaps the program file could leave FMOS
	// half-replaced. The header already says to wait.
	if m.updates.installing && (key == "q" || key == "ctrl+c") {
		return m, nil
	}

	switch m.screen {
	case taskScreen:
		return m.handleTaskKey(key)
	case reviewScreen:
		return m.handleReviewKey(key)
	case pickScreen:
		return m.handlePickerKey(key)
	case pagesScreen:
		return m.handlePagesKey(key)
	case monitorScreen:
		return m.handleMonitorKey(key)
	case sectionScreen:
		return m.handleSectionKey(key)
	default:
		return m.handleMenuKey(key)
	}
}

func (m model) handleMenuKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k", "w":
		m.cursor = max(m.cursor-1, 0)
	case "down", "j", "s":
		m.cursor = min(m.cursor+1, len(menuItems)-1)
	case "enter":
		if m.section().id == "quit" && !m.updates.installing {
			return m, tea.Quit
		}
		if m.section().id == "quit" {
			return m, nil
		}
		m.screen = sectionScreen
		m.actionCursor = 0
		m.detailTop = 0
		m.notice = ""
		m.confirmDeleteLogs = false
		m.mascot.saveNote = ""
		if m.section().id == "mascot" {
			m.actionCursor = mascotIndex(m.mascot.id)
		}
	}
	return m, nil
}

func (m model) handleSectionKey(key string) (tea.Model, tea.Cmd) {
	isLogs := m.section().id == "logs" && m.logsAvailable()
	if isLogs && m.confirmDeleteLogs {
		return m.handleDeleteLogsKey(key)
	}
	sectionActions := actions.InSection(m.section().id)
	choices := len(sectionActions)
	switch {
	case m.section().id == "mascot":
		choices = len(mascotChoices) + 1 // the mascots, then the intro switch
	case isLogs:
		choices = len(logChoices)
	}
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = menuScreen
		m.notice = ""
	case "up", "k", "w":
		m.actionCursor = max(m.actionCursor-1, 0)
		m.detailTop = 0
		m.notice = "" // it was about the entry the cursor left
	case "down", "j", "s":
		m.actionCursor = min(m.actionCursor+1, max(choices-1, 0))
		m.detailTop = 0
		m.notice = ""
	case "pgup":
		m.detailTop = max(m.detailTop-5, 0)
	case "pgdown":
		m.detailTop = min(m.detailTop+5, m.detailMaxTop())
	case "enter":
		switch {
		case m.section().id == "updates":
			return m.handleUpdatesEnter()
		case m.section().id == "mascot":
			return m.chooseMascot(), nil
		case isLogs:
			return m.handleLogsEnter(), nil
		case len(sectionActions) > 0:
			return m.chooseAction(sectionActions[m.actionCursor])
		}
	}
	return m, nil
}

// section returns the selected menu item.
func (m model) section() menuItem {
	return menuItems[m.cursor]
}

// logsAvailable reports whether this session's log is being saved.
func (m model) logsAvailable() bool {
	return m.log != nil && m.logErr == nil
}
