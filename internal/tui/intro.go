package tui

import (
	"math/rand/v2"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// The intro is a short animation when FMOS opens: scrambled characters
// settle into the skull and the FMOS title, as if being decoded. Any key
// skips it. It never plays when FMOS reopens itself as Administrator, and
// the Mascot menu turns it off.

const (
	introTick = 50 * time.Millisecond
	// introFrames is the whole intro: about 2 seconds of animation (the last
	// characters settle around frame 40), then 3 seconds to see the logo.
	introFrames = 100
	// introNoise is how many frames a character flickers before it settles.
	introNoise = 10
	// introEyesAt is when the skull's eyes light up.
	introEyesAt = 26
)

// introGlyphs are the scrambled characters shown while the picture decodes.
const introGlyphs = `!<>-_/\[]{}=+*^?#$%&01`

// introTickMsg moves the intro along by one frame.
type introTickMsg struct{}

func tickIntro() tea.Cmd {
	return tea.Tick(introTick, func(time.Time) tea.Msg { return introTickMsg{} })
}

// introKind says how a character of the intro picture is drawn.
type introKind int

const (
	kindSpace introKind = iota
	kindBone
	kindEye
	kindTitle
	kindSubtitle
	kindMuted
)

// introCell is one character of the intro picture.
type introCell struct {
	char   rune
	kind   introKind
	settle int // the frame at which it stops flickering
}

// introPicture is a whole picture: the skull with the title, or the title
// alone for smaller windows.
type introPicture [][]introCell

func (p introPicture) width() int {
	width := 0
	for _, row := range p {
		width = max(width, len(row))
	}
	return width
}

// introState is the intro while it plays.
type introState struct {
	frame int
	rng   *rand.Rand
	full  introPicture // the skull and the title
	title introPicture // the title alone
}

// newIntro prepares the intro with the chosen mascot's picture, or the
// title alone when art is nil (the mascot is off).
func newIntro(version string, art *mascotArt) *introState {
	rng := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 7))
	title := introTitle(version, rng)
	full := title
	if art != nil {
		full = besideArt(introArt(*art, rng), art.width, title)
	}
	return &introState{rng: rng, full: full, title: title}
}

// introArt is a mascot's picture as intro cells, with its eyes looking
// ahead and its mouth closed. Its eyes light up last, and its artist's
// signature appears in gray.
func introArt(art mascotArt, rng *rand.Rand) introPicture {
	lines := art.plainLines()
	eyeRow := len(art.top)

	// Where the pupils are in the eye row. With no pupil set (the devil),
	// Index finds "" at the start of each one-character eye piece.
	pupils := map[int]bool{}
	column := 0
	for i, piece := range art.eyes(0) {
		if i%2 == 1 {
			if at := strings.Index(piece, art.pupil); at >= 0 {
				pupils[column+at] = true
			}
		}
		column += len(piece)
	}

	picture := make(introPicture, len(lines))
	for y, line := range lines {
		signatureAt := -1
		if art.signature != "" {
			signatureAt = strings.Index(line, art.signature)
		}
		for x, char := range line {
			cell := introCell{char: char, kind: kindBone, settle: rng.IntN(22)}
			switch {
			case char == ' ':
				cell.kind = kindSpace
			case y == eyeRow && pupils[x]:
				cell.kind, cell.settle = kindEye, introEyesAt
			case signatureAt >= 0 && x >= signatureAt && x < signatureAt+len(art.signature):
				cell.kind, cell.settle = kindMuted, 36
			}
			picture[y] = append(picture[y], cell)
		}
	}
	return picture
}

// introLetters are the title's block letters, five rows each. Every # is
// drawn two columns wide.
var introLetters = [][]string{
	{"#####", "#....", "####.", "#....", "#...."}, // F
	{"#...#", "##.##", "#.#.#", "#...#", "#...#"}, // M
	{".###.", "#...#", "#...#", "#...#", ".###."}, // O
	{".####", "#....", ".###.", "....#", "####."}, // S
}

// introTitle is "FMOS" in block letters, with "Fix My OS" and the version
// under it.
func introTitle(version string, rng *rand.Rand) introPicture {
	var picture introPicture
	for row := 0; row < 5; row++ {
		var cells []introCell
		for i, letter := range introLetters {
			if i > 0 {
				cells = append(cells, introCell{char: ' '}, introCell{char: ' '})
			}
			for _, pixel := range letter[row] {
				cell := introCell{char: ' '}
				if pixel == '#' {
					cell = introCell{char: '█', kind: kindTitle, settle: 12 + rng.IntN(18)}
				}
				cells = append(cells, cell, cell)
			}
		}
		picture = append(picture, cells)
	}
	width := picture.width()

	centred := func(text string, kind introKind, from, step int) []introCell {
		cells := make([]introCell, (width-len(text))/2)
		for i := range cells {
			cells[i] = introCell{char: ' '}
		}
		for i, char := range text {
			cell := introCell{char: char, kind: kind, settle: from + i/step}
			if char == ' ' {
				cell.kind = kindSpace
			}
			cells = append(cells, cell)
		}
		return cells
	}
	return append(picture,
		nil,
		centred("Fix My OS", kindSubtitle, 30, 1),
		centred("version "+version, kindMuted, 36, 4),
	)
}

// besideArt puts the title to the right of the mascot's picture, which is
// artWidth columns wide, centred from top to bottom.
func besideArt(skull introPicture, artWidth int, title introPicture) introPicture {
	const gap = 4
	top := (len(skull) - len(title)) / 2
	picture := make(introPicture, len(skull))
	for y := range skull {
		row := append([]introCell{}, skull[y]...)
		if t := y - top; t >= 0 && t < len(title) {
			for len(row) < artWidth+gap {
				row = append(row, introCell{char: ' '})
			}
			row = append(row, title[t]...)
		}
		picture[y] = row
	}
	return picture
}

// pictureFor picks the biggest picture that fits the window, or returns
// false when none does.
func (s *introState) pictureFor(width, height int) (introPicture, bool) {
	for _, picture := range []introPicture{s.full, s.title} {
		if picture.width() <= width-2 && len(picture) <= height-2 {
			return picture, true
		}
	}
	return nil, false
}

// updateIntro moves the intro along, and ends it after its last frame or
// when the window is too small for it.
func (m model) updateIntro() (tea.Model, tea.Cmd) {
	if m.intro == nil {
		return m, nil
	}
	m.intro.frame++
	if _, fits := m.intro.pictureFor(m.width, m.height); !fits || m.intro.frame >= introFrames {
		m.intro = nil
		return m, nil
	}
	return m, tickIntro()
}

// renderIntro draws one frame of the intro in the middle of the window,
// with a note that any key skips it.
func (m model) renderIntro() string {
	s := m.intro
	picture, ok := s.pictureFor(m.width, m.height)
	if !ok {
		return ""
	}

	// Now and then, a couple of rows jump sideways for one frame.
	glitched := map[int]bool{}
	if s.frame == 5 || s.frame == 11 || s.frame == 18 || s.frame == 24 {
		glitched[s.rng.IntN(len(picture))] = true
		glitched[s.rng.IntN(len(picture))] = true
	}

	lines := make([]string, len(picture))
	for y, row := range picture {
		var line strings.Builder
		if glitched[y] {
			line.WriteString("  ")
		}
		// Characters with the same look are drawn together, which keeps
		// each frame small.
		var run strings.Builder
		runStyle := lipgloss.NewStyle()
		flush := func() {
			line.WriteString(runStyle.Render(run.String()))
			run.Reset()
		}
		for _, cell := range row {
			char, style := s.cellAt(cell)
			if style.GetForeground() != runStyle.GetForeground() || style.GetBold() != runStyle.GetBold() {
				flush()
				runStyle = style
			}
			run.WriteRune(char)
		}
		flush()
		// Every row gets the same width, so the picture stays in one piece
		// when it is centred. A glitched row is two columns longer already.
		padding := picture.width() + 2 - len(row)
		if glitched[y] {
			padding -= 2
		}
		line.WriteString(strings.Repeat(" ", padding))
		lines[y] = line.String()
	}

	hint := mutedStyle.Render("Press any key to skip")
	return lipgloss.Place(m.width, m.height-1, lipgloss.Center, lipgloss.Center, strings.Join(lines, "\n")) +
		"\n" + lipgloss.PlaceHorizontal(m.width, lipgloss.Center, hint)
}

// cellAt is how a cell looks in the current frame: blank before it
// appears, a flickering scrambled character, then its real character.
func (s *introState) cellAt(cell introCell) (rune, lipgloss.Style) {
	plain := lipgloss.NewStyle()
	switch {
	case cell.kind == kindSpace:
		return ' ', plain
	case cell.kind == kindEye:
		// The eyes flicker on.
		if s.frame < introEyesAt || s.frame == introEyesAt+2 || s.frame == introEyesAt+3 || s.frame == introEyesAt+6 {
			return ' ', plain
		}
		return cell.char, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.BrightRed)
	case s.frame >= cell.settle:
		return cell.char, introStyle(cell.kind)
	case s.frame >= cell.settle-introNoise && cell.kind != kindSubtitle && cell.kind != kindMuted:
		glyphs := []rune(introGlyphs)
		return glyphs[s.rng.IntN(len(glyphs))], lipgloss.NewStyle().Foreground(lipgloss.Green)
	default:
		return ' ', plain
	}
}

// introStyle is how a settled character of each kind looks.
func introStyle(kind introKind) lipgloss.Style {
	switch kind {
	case kindBone:
		return lipgloss.NewStyle().Foreground(lipgloss.BrightWhite)
	case kindTitle:
		return lipgloss.NewStyle().Bold(true).Foreground(accent)
	case kindSubtitle:
		return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.BrightWhite)
	default:
		return mutedStyle
	}
}
