package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/GioMonci/FMOS/internal/platform"
)

// logChoices are the buttons on the Logs screen, in order.
var logChoices = []string{"Open logs folder", "Delete old logs"}

const (
	openLogsChoice = iota
	deleteLogsChoice
)

// logsBody shows where this session's log is being saved, with buttons to
// open the logs folder and delete old logs, or the question asked before
// deleting them.
func (m model) logsBody() string {
	if !m.logsAvailable() {
		return logProblem(m.logErr)
	}
	if m.confirmDeleteLogs {
		return titleStyle.Render(fmt.Sprintf("Delete %s?", logCount(m.oldLogCount))) + "\n\n" +
			"This includes old Monitor PC recordings. They are deleted for good and " +
			"cannot be brought back. This session's log and recordings are kept. If someone is helping you, send them the logs they need first.\n\n" +
			"Press Y to delete them, or Esc to keep them."
	}
	body := "This session is being saved to:\n" + m.log.Path() + "\n\n" +
		choiceList(logChoices, m.actionCursor)
	if m.notice != "" {
		body += "\n\n" + mutedStyle.Render(m.notice)
	}
	return body
}

// handleLogsEnter presses the selected button on the Logs screen.
func (m model) handleLogsEnter() model {
	if m.actionCursor == openLogsChoice {
		m.notice = m.openLogsFolder()
		return m
	}
	names, err := m.log.OldLogs()
	switch {
	case err != nil:
		m.notice = "Could not look for old logs: " + err.Error()
	case len(names) == 0:
		m.notice = "There are no old logs to delete. Only this session's log is there."
	default:
		m.notice = ""
		m.oldLogCount = len(names)
		m.confirmDeleteLogs = true
	}
	return m
}

// handleDeleteLogsKey answers the "Delete old logs?" question. Only Y
// deletes, never Enter, so a repeated key press cannot delete anything.
func (m model) handleDeleteLogsKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "y", "Y":
		m.confirmDeleteLogs = false
		m.notice = m.deleteOldLogs()
	case "esc", "n", "N":
		m.confirmDeleteLogs = false
		m.notice = "Nothing was deleted."
	}
	return m, nil
}

// deleteOldLogs deletes the earlier sessions' logs, records that in this
// session's log, and returns a short message saying how it went.
func (m model) deleteOldLogs() string {
	deleted, failed, err := m.log.DeleteOldLogs()
	message := fmt.Sprintf("Deleted %s. This session's log was kept.", logCount(deleted))
	if failed > 0 {
		message += fmt.Sprintf(" %s could not be deleted. This happens when another "+
			"FMOS window is still using it; close that window and try again.", logCount(failed))
	} else if err != nil {
		message = "Could not delete the old logs: " + err.Error()
	}
	note := fmt.Sprintf("Deleted %s at the user's request.", logCount(deleted))
	if err != nil {
		note += fmt.Sprintf(" Not deleted: %v", err)
	}
	if logErr := m.log.Note(note); logErr != nil {
		message += " This could not be written to the log: " + logErr.Error()
	}
	return message
}

// logCount says how many logs, such as "1 old log" or "12 old logs".
func logCount(count int) string {
	if count == 1 {
		return "1 old log"
	}
	return fmt.Sprintf("%d old logs", count)
}

// logsKeyHints are the keys that work on the Logs screen.
func (m model) logsKeyHints() []hint {
	quit := hint{key: "q", does: "quit"}
	if m.confirmDeleteLogs {
		return []hint{{key: "y", does: "delete"}, {key: "esc", does: "keep them"}, quit}
	}
	enter := hint{key: "enter", does: "open logs folder"}
	if m.actionCursor == deleteLogsChoice {
		enter.does = "delete old logs"
	}
	return []hint{{key: "↑↓", does: "move"}, enter, {key: "esc", does: "back"}, quit}
}

// openLogsFolder opens the logs folder in the system's file manager and
// returns a short message saying how it went.
func (m model) openLogsFolder() string {
	if err := platform.OpenFolder(m.log.Dir()); err != nil {
		return "Could not open the logs folder: " + err.Error()
	}
	return "Opened the logs folder."
}
