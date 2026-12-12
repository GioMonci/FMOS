package tui

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/GioMonci/FMOS/internal/actions"
	"github.com/GioMonci/FMOS/internal/monitor"
	"github.com/GioMonci/FMOS/internal/platform"
	"github.com/GioMonci/FMOS/internal/runner"
)

// The Monitor PC screen records what is using the computer while it is
// open, then shows what used it most. It only reads: FMOS never ends,
// suspends, or changes a process from here.

// monitorState is the Monitor PC screen: a recording while it runs, and
// its results once it stops.
type monitorState struct {
	action     actions.Action
	recorder   *monitor.Recorder
	started    time.Time
	now        time.Time
	latest     monitor.Update
	csvName    string // the recording's file name, "" when it is not saved
	csvProblem string // why the recording is not saved, if it is not

	done       bool
	summary    monitor.Summary
	checked    []monitor.Program   // the busiest programs, whose signatures are checked
	signatures []monitor.Signature // one per checked program, nil until the check finishes
	top        int                 // first line shown when the results scroll
	notice     string
}

type (
	monitorUpdateMsg monitor.Update
	monitorTickMsg   time.Time
	signaturesMsg    []monitor.Signature
)

// startMonitor starts a recording and opens its screen. The samples go into
// a CSV file in the logs folder as they are taken; without logs, the
// recording still runs and only the results on screen are kept.
func (m model) startMonitor(action actions.Action) (model, tea.Cmd) {
	started := time.Now()
	state := &monitorState{action: action, started: started, now: started}
	var file io.WriteCloser
	switch {
	case m.logsAvailable():
		created, err := m.log.CreateRecording(started)
		if err != nil {
			state.csvProblem = err.Error()
		} else {
			file = created
			state.csvName = filepath.Base(created.Name())
		}
	default:
		state.csvProblem = logProblem(m.logErr)
	}
	recorder, err := monitor.Start(file)
	if err != nil {
		m.notice = "Could not start Monitor PC: " + err.Error() + "."
		return m, nil
	}
	state.recorder = recorder
	m.monitor = state
	m.screen = monitorScreen
	m.notice = ""
	m.writeNote("Monitor PC: started recording" + recordingNote(state))
	return m, m.monitorCmds()
}

// monitorCmds waits for the recording's next update and keeps the elapsed
// time current.
func (m model) monitorCmds() tea.Cmd {
	return tea.Batch(waitForMonitor(m.monitor.recorder.Updates), tickMonitor())
}

func recordingNote(state *monitorState) string {
	if state.csvName != "" {
		return " to " + state.csvName
	}
	return " (not saved to a file: " + state.csvProblem + ")"
}

func waitForMonitor(updates <-chan monitor.Update) tea.Cmd {
	return func() tea.Msg { return monitorUpdateMsg(<-updates) }
}

func tickMonitor() tea.Cmd {
	return tea.Tick(time.Second, func(now time.Time) tea.Msg { return monitorTickMsg(now) })
}

// updateMonitor handles the recording's updates, the clock, and the
// signature check's result.
func (m model) updateMonitor(msg tea.Msg) (tea.Model, tea.Cmd) {
	s := m.monitor
	if s == nil {
		return m, nil
	}
	switch msg := msg.(type) {
	case monitorUpdateMsg:
		if s.done {
			return m, nil
		}
		update := monitor.Update(msg)
		if update.Err != nil {
			s.notice = "A sample failed: " + update.Err.Error() + ". Monitor PC keeps recording."
		} else {
			s.latest = update
			s.notice = ""
		}
		return m, waitForMonitor(s.recorder.Updates)
	case monitorTickMsg:
		if !s.done {
			s.now = time.Time(msg)
			return m, tickMonitor()
		}
	case signaturesMsg:
		s.signatures = []monitor.Signature(msg)
		for i, program := range s.checked {
			signature := s.signatures[i]
			if program.Path == "" {
				continue
			}
			text := signature.Status
			if signature.Signer != "" {
				text += ", signed by " + signature.Signer
			}
			m.writeNote("Monitor PC: signature of " + program.Path + ": " + text)
		}
	}
	return m, nil
}

// stopMonitor ends the recording, writes its summary to the session log,
// and starts checking the busiest programs' signatures.
func (m model) stopMonitor() (model, tea.Cmd) {
	s := m.monitor
	if s == nil || s.done {
		return m, nil
	}
	summary, csvErr := s.recorder.Stop()
	s.done = true
	s.summary = summary
	s.top = 0
	if csvErr != nil {
		s.csvProblem = "the recording file could not be written: " + csvErr.Error()
		s.csvName = ""
	}
	s.checked = programsToCheck(summary)
	if m.log != nil {
		if err := m.log.LogRecording(monitorLogSummary(s), monitorLogLines(s)); err != nil {
			m.logErr = err
		}
	}
	m.mascot.say(monitorReaction(s))

	var paths []string
	for _, program := range s.checked {
		paths = append(paths, program.Path)
	}
	command, ok := monitor.SignatureCommand(paths)
	if !ok {
		s.signatures = make([]monitor.Signature, len(s.checked))
		return m, nil
	}
	count := len(paths)
	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		result := runner.Run(ctx, command, func(string, bool) {})
		return signaturesMsg(monitor.ParseSignatures(result.Output, count))
	}
}

// programsToCheck picks the programs worth a closer look: the busiest on
// the processor and graphics card, and those busy while the user was away.
func programsToCheck(summary monitor.Summary) []monitor.Program {
	var list []monitor.Program
	seen := map[string]bool{}
	add := func(programs []monitor.Program) {
		for _, program := range programs {
			key := strings.ToLower(program.Path + "|" + program.Name)
			busy := program.Peak(monitor.CPU) >= monitor.BusyPercent ||
				program.Peak(monitor.GPU) >= monitor.BusyPercent || program.BusyAwaySamples > 0
			if busy && !seen[key] {
				seen[key] = true
				list = append(list, program)
			}
		}
	}
	add(summary.TopAway(3))
	add(summary.Top(monitor.CPU, 3))
	add(summary.Top(monitor.GPU, 3))
	return list
}

// handleMonitorKey handles keys on the Monitor PC screen. While recording,
// Esc stops and shows the results, and Q stops and quits; the recording is
// saved either way.
func (m model) handleMonitorKey(key string) (tea.Model, tea.Cmd) {
	s := m.monitor
	if !s.done {
		switch key {
		case "esc":
			return m.stopMonitor()
		case "q", "ctrl+c":
			m, _ = m.stopMonitor()
			return m, tea.Quit
		}
		return m, nil
	}
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.screen = sectionScreen
		m.notice = ""
	case "up", "k", "w":
		s.top = max(s.top-1, 0)
	case "down", "j", "s":
		s.top = min(s.top+1, m.monitorMaxTop())
	case "pgup":
		s.top = max(s.top-5, 0)
	case "pgdown":
		s.top = min(s.top+5, m.monitorMaxTop())
	}
	return m, nil
}

// renderMonitor draws the Monitor PC screen.
func (m model) renderMonitor(width, height int) string {
	s := m.monitor
	textWidth, rows := boxInner(width, height)
	if !s.done {
		lines := m.recordingLines(textWidth)
		return box("Monitor PC: recording", scrollArea(lines, textWidth, rows, 0), width, height, attention)
	}
	lines := m.resultLines(textWidth)
	top := clampTop(s.top, len(lines), rows)
	return box("Monitor PC: results", scrollArea(lines, textWidth, rows, top), width, height, accent)
}

// recordingLines is what the screen shows while it records.
func (m model) recordingLines(width int) []string {
	s := m.monitor
	var lines []string
	add := func(text string) { lines = append(lines, wrapLines(text, width)...) }
	note := func(text string) {
		lines = append(lines, "")
		lines = append(lines, wrapLines(headingStyle.Render("[i]")+" "+text, width)...)
	}

	add(titleStyle.Render("Recording") + fmt.Sprintf(" since %s, for %s. ",
		s.started.Format("3:04 PM"), formatElapsed(s.now.Sub(s.started))) +
		mutedStyle.Render(fmt.Sprintf("%d samples, one every %d seconds.",
			s.latest.Samples, int(monitor.Interval.Seconds()))))
	if s.latest.Samples > 0 {
		if s.latest.Away {
			add("You are away: no key press or mouse movement for " + formatElapsed(s.latest.Idle) + ".")
		} else {
			add("You are here. After " + formatElapsed(monitor.AwayAfter) + " without a key press " +
				"or mouse movement, FMOS counts you as away.")
		}
	}

	lines = append(lines, "", headingStyle.Render("BUSIEST RIGHT NOW"))
	switch {
	case s.latest.Samples == 0:
		lines = append(lines, mutedStyle.Render("Taking the first samples..."))
	case len(s.latest.Top) == 0:
		lines = append(lines, mutedStyle.Render("Nothing is using the processor right now."))
	default:
		for _, process := range s.latest.Top {
			text := fmt.Sprintf("%5.1f%% processor   %s memory", process.CPU, monitor.FormatMB(process.MemoryMB))
			if s.latest.GPUAvailable {
				text += fmt.Sprintf("   %.0f%% graphics", process.GPU)
			}
			lines = append(lines, programColumn(process.Name, width)+text)
		}
	}

	note(lipgloss.NewStyle().Bold(true).Foreground(attention).Render("Do not close this window. " +
		"Press Esc when you are back to stop and see the results."))
	note("While it records, FMOS keeps your PC from going to sleep on its own, because " +
		"a sleeping PC runs nothing. The screen can still turn off, and closing a laptop's " +
		"lid or choosing Sleep still puts it to sleep. This changes no settings and ends " +
		"when you stop.")
	if s.csvName != "" {
		note("Every sample is saved as it is taken, to " + s.csvName + " in the logs folder " +
			"(Logs > Open logs folder). It opens in Excel.")
	} else {
		note("The samples are not saved to a file, because " + s.csvProblem + ". The results " +
			"still show here when you stop.")
	}
	if s.latest.Skipped > 0 {
		note(skippedNote(s.latest.Skipped))
	}
	if s.latest.Samples > 0 && !s.latest.GPUAvailable {
		note("Windows does not report graphics card use on this PC (it needs Windows 10 " +
			"from late 2017 or newer and a current graphics driver), so only the processor, " +
			"memory, and disk are recorded.")
	}
	if s.notice != "" {
		lines = append(lines, "")
		add(warningStyle.Render(s.notice))
	}
	return lines
}

// resultLines is what the screen shows once the recording stops: how long
// it ran, the busiest programs as text bar charts, and what to make of them.
func (m model) resultLines(width int) []string {
	s := m.monitor
	sum := s.summary
	var lines []string
	add := func(text string) { lines = append(lines, wrapLines(text, width)...) }

	recorded := fmt.Sprintf("Recorded for %s (%d samples).", formatElapsed(sum.Duration()), sum.Samples)
	if sum.Samples > 0 {
		away := time.Duration(sum.AwaySamples) * monitor.Interval
		recorded += " You were away for " + formatElapsed(away) + " of it."
	}
	add(recorded)
	if sum.Samples == 0 {
		lines = append(lines, "")
		add("The recording stopped before its first sample, so there is nothing to show. " +
			"Let it run for at least a minute next time.")
		return append(lines, m.monitorFooter(width)...)
	}

	chart := func(title, note string, metric monitor.Metric, full float64, format func(float64) string, busy bool) {
		lines = append(lines, "", headingStyle.Render(title)+" "+mutedStyle.Render(note))
		top := sum.Top(metric, 5)
		if len(top) == 0 {
			lines = append(lines, mutedStyle.Render("Nothing used it noticeably."))
			return
		}
		scale := full
		if scale == 0 {
			scale = top[0].Average(metric, sum.Samples)
		}
		for _, program := range top {
			average := program.Average(metric, sum.Samples)
			text := programColumn(program.Name, width) + textBar(average, scale, barWidth(width)) +
				fmt.Sprintf(" %s  peak %s", format(average), strings.TrimSpace(format(program.Peak(metric))))
			if total, away := program.Busy(metric); busy && total > 0 {
				text += "  busy " + formatElapsed(total)
				if away > 0 {
					text += ", " + formatElapsed(away) +
						" while you were away"
				}
			}
			lines = append(lines, lipgloss.NewStyle().MaxWidth(width).Render(text))
		}
	}
	percent := func(value float64) string { return fmt.Sprintf("%5.1f%%", value) }
	chart("PROCESSOR", "(average, all cores together)", monitor.CPU, 100, percent, true)
	if sum.GPUAvailable {
		chart("GRAPHICS CARD", "(average, busiest engine)", monitor.GPU, 100, percent, true)
	} else {
		lines = append(lines, "", headingStyle.Render("GRAPHICS CARD"))
		add(mutedStyle.Render("Windows does not report graphics card use on this PC."))
	}
	chart("MEMORY", "(average)", monitor.Memory, 0, monitor.FormatMB, false)
	chart("READS AND WRITES", "(average: files, network, and data passed between programs)",
		monitor.Disk, 0, func(value float64) string { return fmt.Sprintf("%.1f MB/s", value) }, false)
	lines = append(lines, "")
	add(mutedStyle.Render(fmt.Sprintf("\"Busy\" means using at least %.0f%% of the processor or "+
		"graphics card. Every copy of a program counts together.", monitor.BusyPercent)))

	lines = append(lines, "", headingStyle.Render("WORTH KNOWING ABOUT"))
	switch {
	case len(s.checked) == 0:
		add("Nothing kept your PC busy while it recorded.")
	case s.signatures == nil:
		add(mutedStyle.Render("Checking the busiest programs' digital signatures..."))
	default:
		for i, program := range s.checked {
			lines = append(lines, "")
			lines = append(lines, titleStyle.Render(program.Name))
			where := program.Path
			if where == "" {
				where = "(location unknown)"
			}
			for _, line := range wrapLines(where, width-3) {
				lines = append(lines, "   "+commandStyle.Render(line))
			}
			for _, line := range wrapLines(monitor.Advice(program, s.signatures[i], monitor.WindowsFolder()), width-3) {
				lines = append(lines, "   "+line)
			}
		}
		lines = append(lines, "")
		add(mutedStyle.Render("FMOS cannot tell whether a program is harmful. A signature only " +
			"shows who made it. When unsure, run Quick virus scan (Tools > Viruses)."))
	}
	return append(lines, m.monitorFooter(width)...)
}

// monitorFooter says where the recording is saved, and what was left out.
func (m model) monitorFooter(width int) []string {
	s := m.monitor
	var lines []string
	note := func(text string) {
		lines = append(lines, "")
		lines = append(lines, wrapLines(headingStyle.Render("[i]")+" "+text, width)...)
	}
	if s.csvName != "" {
		note("Every sample is in " + s.csvName + " in the logs folder (Logs > Open logs " +
			"folder). Open it in Excel for more detail or your own charts.")
	} else if s.csvProblem != "" {
		note("The samples were not saved to a file, because " + s.csvProblem + ".")
	}
	if s.summary.MostSkipped > 0 {
		note(skippedNote(s.summary.MostSkipped))
	}
	if s.notice != "" {
		lines = append(lines, "")
		lines = append(lines, wrapLines(warningStyle.Render(s.notice), width)...)
	}
	return lines
}

// programColumn is a program name cut or padded to a fixed width, so the
// bars line up.
func programColumn(name string, width int) string {
	column := min(max(width/4, 14), 26)
	if lipgloss.Width(name) > column-1 {
		name = string([]rune(name)[:column-2]) + "…"
	}
	return name + strings.Repeat(" ", column-lipgloss.Width(name))
}

// barWidth is how wide the bars are: narrower in a small window.
func barWidth(width int) int {
	return min(max(width-70, 8), 24)
}

// textBar draws value out of full as a bar of solid and light blocks, so it
// reads without color.
func textBar(value, full float64, width int) string {
	filled := 0
	if full > 0 {
		filled = int(value/full*float64(width) + 0.5)
	}
	if value > 0 && filled == 0 {
		filled = 1 // anything used at all shows
	}
	filled = min(max(filled, 0), width)
	return goodStyle.Render(strings.Repeat("█", filled)) + mutedStyle.Render(strings.Repeat("░", width-filled))
}

// monitorMaxTop is the furthest the results can scroll down.
func (m model) monitorMaxTop() int {
	textWidth, rows := boxInner(m.layoutWidth(), m.bodyHeightWithoutHints())
	return max(len(m.resultLines(textWidth))-rows, 0)
}

// monitorKeyHints are the keys that work on the Monitor PC screen.
func (m model) monitorKeyHints() []hint {
	s := m.monitor
	if !s.done {
		return []hint{{key: "esc", does: "stop and see results", main: true}, {key: "q", does: "stop and quit"}}
	}
	var hints []hint
	if m.monitorMaxTop() > 0 {
		hints = append(hints, hint{key: "↑↓ pgup pgdn", does: "scroll"})
	}
	return append(hints, hint{key: "esc", does: "back"}, hint{key: "q", does: "quit"})
}

// monitorLogSummary is the recording's line in the end-of-session summary.
func monitorLogSummary(s *monitorState) string {
	return fmt.Sprintf("recorded for %s, %d samples", formatElapsed(s.summary.Duration()), s.summary.Samples)
}

// monitorLogLines describe the recording for the session log.
func monitorLogLines(s *monitorState) []string {
	sum := s.summary
	lines := []string{
		"Started:   " + sum.Started.Format("2006-01-02 15:04:05"),
		"Ended:     " + sum.Ended.Format("2006-01-02 15:04:05"),
		"Duration:  " + formatElapsed(sum.Duration()),
		fmt.Sprintf("Samples:   %d, one every %s; the user was away in %d", sum.Samples, monitor.Interval, sum.AwaySamples),
		fmt.Sprintf("Admin:     %s; up to %d processes could not be read", yesNo(platform.IsAdmin()), sum.MostSkipped),
	}
	if sum.GPUAvailable {
		lines = append(lines, "Graphics:  recorded")
	} else {
		lines = append(lines, "Graphics:  not reported by Windows")
	}
	if s.csvName != "" {
		lines = append(lines, "Recording: "+s.csvName+" (in the logs folder)")
	} else {
		lines = append(lines, "Recording: not saved to a file: "+s.csvProblem)
	}
	section := func(title string, metric monitor.Metric, format func(float64) string) {
		top := sum.Top(metric, 5)
		if len(top) == 0 {
			return
		}
		lines = append(lines, title+" (average, peak):")
		for _, program := range top {
			text := fmt.Sprintf("  %s: %s, peak %s", program.Name, format(program.Average(metric, sum.Samples)),
				format(program.Peak(metric)))
			if total, away := program.Busy(metric); total > 0 {
				text += fmt.Sprintf(", busy %s (%s while away)", formatElapsed(total), formatElapsed(away))
			}
			if program.Path != "" {
				text += ", " + program.Path
			}
			lines = append(lines, text)
		}
	}
	percent := func(value float64) string { return fmt.Sprintf("%.1f%%", value) }
	section("Processor", monitor.CPU, percent)
	section("Graphics card", monitor.GPU, percent)
	section("Memory", monitor.Memory, monitor.FormatMB)
	section("Reads and writes", monitor.Disk, func(value float64) string { return fmt.Sprintf("%.1f MB/s", value) })
	return lines
}

// monitorReaction is what the mascot says about the recording.
func monitorReaction(s *monitorState) string {
	top := s.summary.Top(monitor.CPU, 1)
	if s.summary.Samples == 0 || len(top) == 0 {
		return "Monitor PC stopped before it found anything."
	}
	return "Monitor PC: " + top[0].Name + " used your processor the most."
}

func yesNo(value bool) string {
	if value {
		return "Yes"
	}
	return "No"
}

// monitorDetailLines say what Monitor PC reads and saves, for its section's
// details box and its review screen.
func monitorDetailLines(width int) []string {
	lines := []string{"", headingStyle.Render("WHAT IT READS")}
	lines = append(lines, wrapLines("Every running program's processor, memory, disk, and "+
		"graphics card use, straight from Windows, and how long since the last key press "+
		"or mouse movement.", width)...)
	lines = append(lines, "", headingStyle.Render("WHAT IT SAVES"))
	return append(lines, wrapLines("The busiest programs of each sample, in a CSV file "+
		"in the logs folder that opens in Excel, and a summary in this session's log.", width)...)
}

// skippedNote explains the processes FMOS could not read. As Administrator
// these are only the few that Windows protects from every program.
func skippedNote(count int) string {
	if platform.IsAdmin() {
		return fmt.Sprintf("%d protected processes could not be read, even as Administrator. "+
			"Windows guards a few of its own processes from every program; this is normal.", count)
	}
	return fmt.Sprintf("%d processes could not be read, because FMOS is not running as "+
		"Administrator. They are mostly parts of Windows.", count)
}
