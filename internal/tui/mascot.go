package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/GioMonci/FMOS/internal/settings"
)

// The mascot keeps the user company under the System panel on the main
// screen. It is decoration only: it never says anything that is not also
// on screen somewhere else, and FMOS hides it when there is no room.

// mascotChoice is a mascot the user can pick on the Mascot screen.
type mascotChoice struct {
	id          string // saved in the settings file; never rename it
	name        string
	description string
}

const defaultMascot = "skull"

var mascotChoices = []mascotChoice{
	{id: "skull", name: "Skull", description: "A friendly skull that shares PC tips and tells you how your scans went."},
	{id: "none", name: "None", description: "No mascot. The main screen shows only your PC's details."},
}

// mascotState is what the mascot is doing right now.
type mascotState struct {
	id       string // the chosen mascot, or "none"
	message  string // what it is saying
	shown    int    // how many letters of the message are showing so far
	frame    int    // counts ticks, for movement
	idle     int    // ticks since the message finished appearing
	nextTip  int    // which tip it says next
	saveNote string // the result of saving a new choice, shown on the Mascot screen
}

// mascotTickMsg moves the mascot along by one step.
type mascotTickMsg struct{}

const (
	mascotTick = 150 * time.Millisecond
	// mascotSlowTick is used when the mascot is not on screen, so FMOS does
	// almost no work for it.
	mascotSlowTick = time.Second
	// tipEvery is how many ticks a finished message stays before the next tip.
	tipEvery = 120 // about 18 seconds
)

func tickMascot(every time.Duration) tea.Cmd {
	return tea.Tick(every, func(time.Time) tea.Msg { return mascotTickMsg{} })
}

// loadMascot reads the saved mascot choice, using the default when nothing
// valid is saved.
func loadMascot() mascotState {
	state := mascotState{id: defaultMascot,
		message: "Hi! Pick something from the menu, and I'll explain what it does before anything runs."}
	saved, err := settings.Load()
	if err == nil && validMascot(saved.Mascot) {
		state.id = saved.Mascot
	}
	return state
}

// mascotIndex is where a mascot is in mascotChoices.
func mascotIndex(id string) int {
	for i, choice := range mascotChoices {
		if choice.id == id {
			return i
		}
	}
	return 0
}

func validMascot(id string) bool {
	for _, choice := range mascotChoices {
		if choice.id == id {
			return true
		}
	}
	return false
}

// updateMascot moves the mascot along: letters appear a few at a time while
// it talks, and after a while it shares the next tip.
func (m model) updateMascot() (tea.Model, tea.Cmd) {
	if m.screen != menuScreen || m.mascot.id == "none" {
		return m, tickMascot(mascotSlowTick)
	}
	mascot := &m.mascot
	mascot.frame++
	if mascot.talking() {
		mascot.shown += 2
		return m, tickMascot(mascotTick)
	}
	mascot.idle++
	if mascot.idle >= tipEvery {
		mascot.say(mascotTips[mascot.nextTip%len(mascotTips)])
		mascot.nextTip++
	}
	return m, tickMascot(mascotTick)
}

// say starts a new message, which appears a few letters at a time.
func (s *mascotState) say(message string) {
	s.message = message
	s.shown = 0
	s.idle = 0
}

// talking reports whether the message is still appearing.
func (s *mascotState) talking() bool {
	return s.shown < len([]rune(s.message))
}

// mascotTips are short, plain-English tips the mascot shares while idle.
var mascotTips = []string{
	"Restart your PC once in a while. It fixes more than you'd think.",
	"Windows acting strange? \"Scan Windows for damage\" checks it and changes nothing.",
	"Back up your important files. Future you will be grateful.",
	"Keep some space free on drive C:. Windows needs room to update.",
	"Slow PC or missing files? \"Check drive health\" takes a few seconds.",
	"Nothing that changes your PC runs until you press Y.",
	"Logs > Open logs folder shows everything FMOS has run.",
	"Install Windows updates. Most of them fix security holes.",
	"A pop-up says your PC is infected and gives a phone number? It's a scam. Close the tab.",
	"Never install a \"PC cleaner\" from an ad.",
	"Dust makes a PC hot and loud. Cleaning the fans helps.",
	"Only press Yes on an Administrator prompt when you started what asked for it.",
}

// skullArt is one size of the skull. Every line is width columns wide. The
// eye row is drawn in code, so the eyes can look around, and the gap line
// goes between the upper teeth and the jaw while the skull talks.
type skullArt struct {
	width  int
	top    []string                // above the eye row
	eyes   func(look int) []string // the eye row in pieces: bone, eye, bone, eye, bone
	middle []string                // below the eye row, down to the upper teeth
	gap    string                  // the open mouth
	jaw    []string                // the lower jaw, which drops while talking
}

// height is the art's height with its mouth open, the tallest it gets.
func (a skullArt) height() int {
	return len(a.top) + 1 + len(a.middle) + 1 + len(a.jaw)
}

// bigSkull is inspired by a skull drawn by Daniel C. Au (dcau) for an ASCII
// art archive: the dome, brow ridge, deep eye sockets, and teeth follow his
// style, redrawn smaller so it fits under the System panel.
var bigSkull = skullArt{
	width: 29,
	top: []string{
		"        _,.-------.,_        ",
		"     ,;~'           '~;,     ",
		"   ,;'                 ';,   ",
		"  ;    .             .    ;  ",
		" ;   ,~~~~~-.   .-~~~~~,   ; ",
		" |  /  .--.  \\ /  .--.  \\  | ",
	},
	eyes: func(look int) []string {
		left := []string{"o   ", " o  ", "   o"}[look+1]
		right := []string{"o   ", "  o ", "   o"}[look+1]
		return []string{" | |  (", left, ") | | (", right, ")  | | "}
	},
	middle: []string{
		" |  \\  '--'  / \\  '--'  /  | ",
		"  \\          /^\\          /  ",
		"   '.       / | \\       .'   ",
		"     'T~\\____!_!____/~T'     ",
	},
	gap: "      |               |      ",
	jaw: []string{
		"      |`IIII_I_I_IIII'|      ",
		"      \\,III I I I III,/      ",
		"       '~~~~~~^~~~~~~'       ",
	},
}

// smallSkull is for windows too short for bigSkull.
var smallSkull = skullArt{
	width: 21,
	top: []string{
		"     .-'''''''-.     ",
		"   .'           '.   ",
		"  /               \\  ",
		" |   .---. .---.   | ",
	},
	eyes: func(look int) []string {
		socket := []string{"o  ", " o ", "  o"}[look+1]
		return []string{" |   (", socket, ") (", socket, ")   | "}
	},
	middle: []string{
		" |   '---' '---'   | ",
		"  \\      /^\\      /  ",
		"   '.           .'   ",
		"    |'|'|'|'|'|'|    ",
	},
	gap: "    |           |    ",
	jaw: []string{
		"    |,|,|,|,|,|,|    ",
		"     '._______.'     ",
	},
}

// lines draws the skull in colour. look is -1, 0, or 1 for where its eyes
// point; open drops its jaw by one line. It always returns height() lines,
// so the layout does not jump while the skull talks.
func (a skullArt) lines(look int, open bool) []string {
	bone := lipgloss.NewStyle().Foreground(lipgloss.BrightWhite)
	eye := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.BrightRed)

	var lines []string
	for _, line := range a.top {
		lines = append(lines, bone.Render(line))
	}
	pieces := a.eyes(look)
	eyeRow := ""
	for i, piece := range pieces {
		if i%2 == 1 {
			piece = strings.Replace(piece, "o", eye.Render("o"), 1)
		} else {
			piece = bone.Render(piece)
		}
		eyeRow += piece
	}
	lines = append(lines, eyeRow)
	for _, line := range a.middle {
		lines = append(lines, bone.Render(line))
	}
	if open {
		lines = append(lines, bone.Render(a.gap))
	}
	for _, line := range a.jaw {
		lines = append(lines, bone.Render(line))
	}
	for len(lines) < a.height() {
		lines = append(lines, strings.Repeat(" ", a.width))
	}
	return lines
}

// minBubbleWidth is the narrowest speech bubble worth drawing beside the skull.
const minBubbleWidth = 18

// mascotBlock draws the mascot and its speech bubble in width columns and at
// most rows lines, or "" when there is no room. It uses the big skull when
// it fits, then the small one, and with little room only the speech bubble.
func (m model) mascotBlock(width, rows int) string {
	mascot := m.mascot
	if mascot.id == "none" || rows < 3 {
		return ""
	}

	const gap = 1
	var art skullArt
	for _, candidate := range []skullArt{bigSkull, smallSkull} {
		if rows >= candidate.height() && width-candidate.width-gap >= minBubbleWidth {
			art = candidate
			break
		}
	}
	if art.width == 0 {
		bubble := speechBubble(mascot.message, mascot.shown, min(width, 50), false)
		if len(bubble) > rows {
			return ""
		}
		return strings.Join(bubble, "\n")
	}

	// The skull drifts slowly from side to side across the free space.
	bubbleWidth := min(width-art.width-gap, 30)
	room := width - art.width - gap - bubbleWidth
	offset := bounce(mascot.frame/8, room)
	look := []int{0, -1, 0, 1}[(mascot.frame/20)%4]
	open := mascot.talking() && mascot.frame%2 == 0

	skull := art.lines(look, open)
	bubble := speechBubble(mascot.message, mascot.shown, bubbleWidth, true)
	// The bubble's tail points at the mouth, a few lines above the jaw.
	mouth := len(art.top) + len(art.middle) - 1
	bubbleTop := max(min(mouth-1, art.height()-len(bubble)), 0)

	lines := make([]string, art.height())
	for i := range lines {
		line := strings.Repeat(" ", offset) + skull[i] + strings.Repeat(" ", gap)
		if j := i - bubbleTop; j >= 0 && j < len(bubble) {
			line += bubble[j]
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

// bounce turns a counter into a position that goes from 0 to limit and
// back again.
func bounce(step, limit int) int {
	if limit <= 0 {
		return 0
	}
	step %= 2 * limit
	if step > limit {
		return 2*limit - step
	}
	return step
}

// speechBubble draws the message in a box, wrapped to fit width. Only the
// first shown letters are visible, but the box is sized for the whole
// message so it does not grow while the mascot talks. With a tail, the
// first text line has a short line on its left pointing at the mascot.
func speechBubble(message string, shown, width int, tail bool) []string {
	textWidth := width - 5 // tail, two borders, two spaces
	wrapped := wrapLines(message, textWidth)
	border := mutedStyle
	text := lipgloss.NewStyle().Foreground(lipgloss.BrightWhite)

	lines := []string{border.Render(" ┌" + strings.Repeat("─", textWidth+2) + "┐")}
	left := 0
	for i, line := range wrapped {
		line = strings.TrimRight(line, " ")
		runes := []rune(line)
		visible := string(runes[:min(max(shown-left, 0), len(runes))])
		left += len(runes) + 1 // the space or line break that wrapping removed
		edge := border.Render(" │ ")
		if i == 0 && tail {
			edge = border.Render("─┤ ")
		}
		lines = append(lines, edge+text.Render(visible)+
			strings.Repeat(" ", textWidth-lipgloss.Width(visible))+border.Render(" │"))
	}
	return append(lines, border.Render(" └"+strings.Repeat("─", textWidth+2)+"┘"))
}

// mascotSectionBody is the Mascot screen: the choices, what the selected one
// is, and a still picture of it.
func (m model) mascotSectionBody() string {
	names := make([]string, 0, len(mascotChoices))
	for _, choice := range mascotChoices {
		name := choice.name
		if choice.id == m.mascot.id {
			name += " (in use)"
		}
		names = append(names, name)
	}
	chosen := mascotChoices[m.actionCursor]
	body := "Pick who keeps you company on the main screen.\n\n" +
		choiceList(names, m.actionCursor) + "\n\n" + chosen.description
	if chosen.id == "skull" {
		body += "\n\n" + strings.Join(bigSkull.lines(0, false)[:bigSkull.height()-1], "\n")
	}
	if m.mascot.saveNote != "" {
		body += "\n\n" + mutedStyle.Render(m.mascot.saveNote)
	}
	return body
}

// chooseMascot switches to the selected mascot and saves the choice.
func (m model) chooseMascot() model {
	choice := mascotChoices[m.actionCursor]
	m.mascot.id = choice.id
	saved, _ := settings.Load() // keep any other saved choices; a damaged file is replaced
	saved.Mascot = choice.id
	if err := settings.Save(saved); err != nil {
		m.mascot.saveNote = "Using " + choice.name + " for now, but FMOS could not save the " +
			"choice for next time: " + err.Error()
		return m
	}
	m.mascot.saveNote = "Saved. FMOS will remember this next time."
	return m
}
