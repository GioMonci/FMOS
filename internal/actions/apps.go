package actions

import (
	"errors"
	"strings"
)

// App is an app FMOS can install with the system's package manager.
type App struct {
	Name        string // shown on screen, such as "Firefox"
	ID          string // the package manager's ID, such as "Mozilla.Firefox"
	Category    string // heading it is listed under, such as "Browsers"
	Description string // one plain-English line about it
}

// InstallAppsID and UpdateAppsID are the IDs of the "Install apps" and
// "Update apps" menu entries.
const (
	InstallAppsID = "install-apps"
	UpdateAppsID  = "update-apps"
)

// ErrNoPackageManager means the package manager FMOS installs apps with
// (winget on Windows) is not on this computer.
var ErrNoPackageManager = errors.New("the app installer is not installed")

// WingetRow is one row of a table winget prints, such as `winget list`.
type WingetRow struct {
	Name      string
	ID        string
	Version   string
	Available string // the newer version, in `winget upgrade`; often empty in `winget list`
}

// ParseWingetTable reads the first table in winget's output. winget lines
// each column up under its heading, and draws a line of dashes under the
// headings, so the columns are found by where the headings start. That
// works in every Windows language, because it never reads the heading
// words. The table ends at the first empty line or summary line. Rows whose
// ID was cut short (winget marks that with "…") are left out, because FMOS
// cannot use a partial ID.
func ParseWingetTable(output []string) []WingetRow {
	dashes := -1
	for i, line := range output {
		trimmed := strings.TrimSpace(line)
		if i > 0 && len(trimmed) >= 10 && strings.Trim(trimmed, "-") == "" {
			dashes = i
			break
		}
	}
	if dashes < 1 {
		return nil
	}
	starts := columnStarts(output[dashes-1])
	if len(starts) < 3 { // Name, Id, and Version at least
		return nil
	}

	var rows []WingetRow
	for _, line := range output[dashes+1:] {
		if strings.TrimSpace(line) == "" {
			break
		}
		cells := cutColumns([]rune(line), starts)
		row := WingetRow{Name: cells[0], ID: cells[1], Version: cells[2]}
		if len(cells) > 3 {
			row.Available = cells[3]
		}
		if row.ID == "" || strings.Contains(row.ID, " ") || strings.Contains(row.ID, "…") {
			continue // a summary line such as "4 upgrades available.", or a cut-off ID
		}
		rows = append(rows, row)
	}
	return rows
}

// columnStarts finds where each heading starts: the first character, and
// every character after a space.
func columnStarts(heading string) []int {
	var starts []int
	previous := ' '
	for i, char := range []rune(heading) {
		if char != ' ' && previous == ' ' {
			starts = append(starts, i)
		}
		previous = char
	}
	return starts
}

// cutColumns splits a row at the heading positions.
func cutColumns(line []rune, starts []int) []string {
	cells := make([]string, len(starts))
	for i, start := range starts {
		end := len(line)
		if i+1 < len(starts) {
			end = min(starts[i+1], len(line))
		}
		if start < end {
			cells[i] = strings.TrimSpace(string(line[start:end]))
		}
	}
	return cells
}
