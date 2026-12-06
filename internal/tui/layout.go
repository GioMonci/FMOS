package tui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/GioMonci/FMOS/internal/actions"
)

// The colors are the 16 basic ANSI colors, so they follow the terminal's own
// color scheme and work in the old Windows console too. Color is never the
// only signal: tags, markers, and the selected row always carry words or
// symbols as well.
var (
	accent    = lipgloss.Cyan
	attention = lipgloss.Yellow

	titleStyle    = lipgloss.NewStyle().Bold(true)
	headingStyle  = lipgloss.NewStyle().Bold(true).Foreground(accent)
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Black).Background(accent)
	mutedStyle    = lipgloss.NewStyle().Foreground(lipgloss.BrightBlack)
	commandStyle  = lipgloss.NewStyle().Foreground(lipgloss.BrightYellow)
	warningStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Red)
	goodStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Green)
	keyStyle      = lipgloss.NewStyle().Foreground(lipgloss.BrightWhite).Background(lipgloss.BrightBlack).Padding(0, 1)
	mainKeyStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Black).Background(attention).Padding(0, 1)
	tagStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Black).Padding(0, 1)
)

// boxFrame is the border plus the padding inside it, on each axis.
const (
	boxFrameWidth  = 4 // a border column and a padding column on each side
	boxFrameHeight = 2 // a border row above and below
)

// box draws a bordered box exactly width columns wide and height rows tall,
// with a title on its first line. Content that does not fit is cut off, so
// callers that may have more lines than fit use scrollArea first.
func box(title, body string, width, height int, border color.Color) string {
	content := titleStyle.Render(title) + "\n\n" + body
	content = cutLines(content, max(height-boxFrameHeight, 1))
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(border).
		Padding(0, 1).
		Width(width).
		Height(height).
		MaxHeight(height).
		Render(content)
}

// boxInner returns how much room a box of the given size has for its text,
// below the title and the blank line under it. Two columns on the right are
// kept for scrollArea's scrollbar, so wrapped text never moves when the
// scrollbar appears.
func boxInner(width, height int) (textWidth, rows int) {
	return max(width-boxFrameWidth-2, 10), max(height-boxFrameHeight-2, 1)
}

// cutLines keeps at most count lines of text.
func cutLines(text string, count int) string {
	lines := strings.Split(text, "\n")
	if len(lines) <= count {
		return text
	}
	return strings.Join(lines[:count], "\n")
}

// wrapLines wraps text to width and splits it into lines.
func wrapLines(text string, width int) []string {
	if text == "" {
		return nil
	}
	return strings.Split(lipgloss.NewStyle().Width(width).Render(text), "\n")
}

// clampTop keeps a scroll position between the first line and the last
// full screen of lines.
func clampTop(top, total, height int) int {
	return max(min(top, total-height), 0)
}

// scrollArea shows rows lines starting at line top, each cut at textWidth.
// It adds two columns on the right: when there are more lines than fit, they
// hold a scrollbar whose solid thumb shows which part is on screen. Callers
// wrap text to textWidth first when they want it wrapped.
func scrollArea(lines []string, textWidth, rows, top int) string {
	top = clampTop(top, len(lines), rows)
	scrolls := len(lines) > rows
	cut := lipgloss.NewStyle().MaxWidth(textWidth)
	pad := lipgloss.NewStyle().Width(textWidth)

	thumbSize, thumbStart := 0, 0
	if scrolls {
		thumbSize = max(rows*rows/len(lines), 1)
		thumbStart = top * (rows - thumbSize) / (len(lines) - rows)
	}

	shown := make([]string, 0, rows)
	for row := 0; row < rows && top+row < len(lines); row++ {
		line := cut.Render(lines[top+row])
		if scrolls {
			bar := mutedStyle.Render("│")
			if row >= thumbStart && row < thumbStart+thumbSize {
				bar = headingStyle.Render("█")
			}
			line = pad.Render(line) + " " + bar
		}
		shown = append(shown, line)
	}
	return strings.Join(shown, "\n")
}

// tags returns colored labels that say what kind of action this is. Each
// tag is a word, so it reads the same without color.
func tags(action actions.Action) string {
	tag := func(text string, color color.Color) string {
		return tagStyle.Background(color).Render(text)
	}
	var list []string
	if action.ChangesSystem {
		list = append(list, tag("CHANGES YOUR SYSTEM", attention))
	} else {
		list = append(list, tag("READ-ONLY", lipgloss.Green))
	}
	if action.NeedsAdmin {
		list = append(list, tag("NEEDS ADMIN", accent))
	}
	if action.NeedsInternet {
		list = append(list, tag("NEEDS INTERNET", lipgloss.BrightBlue))
	}
	if action.MayNeedRestart {
		list = append(list, tagStyle.Background(lipgloss.Magenta).Foreground(lipgloss.BrightWhite).
			Render("MAY NEED A RESTART"))
	}
	return strings.Join(list, " ")
}

// hint is one key and what it does, shown at the bottom of the screen.
type hint struct {
	key  string // such as "enter"; empty for a message without a key
	does string
	main bool // the key that goes ahead, such as Y on the review screen
}

// renderHints draws the key hints, each key as a small key cap. A hint
// never breaks across lines; when they do not fit on one line, whole hints
// move to the next.
func renderHints(hints []hint, width int) string {
	var lines []string
	line := ""
	for _, h := range hints {
		var part string
		switch {
		case h.key == "":
			part = mutedStyle.Render(h.does)
		case h.main:
			part = mainKeyStyle.Render(h.key) + " " + titleStyle.Render(h.does)
		default:
			part = keyStyle.Render(h.key) + " " + mutedStyle.Render(h.does)
		}
		switch {
		case line == "":
			line = part
		case lipgloss.Width(line)+3+lipgloss.Width(part) <= width:
			line += "   " + part
		default:
			lines = append(lines, line)
			line = part
		}
	}
	lines = append(lines, line)
	return lipgloss.NewStyle().MaxWidth(width).Render(strings.Join(lines, "\n"))
}
