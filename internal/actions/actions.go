// Package actions lists what FMOS can run from its menu, with everything the
// user should know before running it. Each operating system's list is in its
// own actions_*.go file.
package actions

import (
	"strings"

	"github.com/GioMonci/FMOS/internal/runner"
)

// Action is one thing FMOS can run from a menu section. It runs one or more
// programs (its Steps), one after another.
type Action struct {
	ID             string // stable name, such as "network-details" (used by --open)
	Section        string // menu section ID, such as "network"
	Group          string // heading the action is listed under in its section, such as "Drives"
	Name           string // shown in the menu
	Description    string // plain-English explanation of what it does
	Steps          []Step // the programs it runs, in order
	NeedsAdmin     bool   // needs Administrator (Windows) or root
	ChangesSystem  bool   // false for read-only actions
	MayNeedRestart bool
	NeedsInternet  bool

	// Independent is true when no step depends on another, such as one
	// install per app: a step that fails does not stop the ones after it.
	Independent bool
	// Picker is true for a menu entry that first opens a screen to pick
	// what to run, such as which apps to install.
	Picker bool
	// WebPages is true for a menu entry that runs nothing: it opens a screen
	// of official web pages to open in the browser, such as the graphics
	// card app's download page.
	WebPages bool
	// Monitor is true for the menu entry that opens Monitor PC, which
	// records what is using the computer while its screen is open.
	Monitor bool
	// Link is a fixed address for a menu entry that runs nothing: choosing
	// it opens the address in its default app, such as a page of the
	// Microsoft Store. Opened is what to tell the user once it has opened.
	Link   string
	Opened string
	// Notes are extra things the review screen must say before Y.
	Notes []string

	// For actions with Findings: what to tell the user when every step gave a
	// good result, and what to tell them otherwise.
	AllGood    string
	NotAllGood string
}

// Step is one program an action runs.
type Step struct {
	Name    string   // short name shown on screen and in the log, such as "DISM full scan"
	Program string   // full path to the program
	Args    []string // arguments, passed exactly as written
	// ExitZeroIsGood is true for programs whose exit code is reliable, such
	// as winget: when no Finding matches, exit code 0 means it worked.
	ExitZeroIsGood bool
	// Done and NotDone, for an ExitZeroIsGood step, replace the general
	// "Done." and "It did not work" with what that program's result means.
	Done    string
	NotDone string
	// KeepGoing is true for a step whose failure does not stop the steps
	// after it, even in a system-changing action, such as a virus
	// definitions update before a scan: the scan still runs with the
	// definitions Defender already has.
	KeepGoing bool
	Label     string // short name for a long command, such as "PowerShell: Get-PhysicalDisk (read-only script)"
	Findings  []Finding
	// Explain, for a step whose output is its result, turns that output into
	// the plain-English lines shown under it. It is only called when the
	// program finished.
	Explain func(output []string) []string
}

// Finding is a sentence a program prints to say what it found, and what that
// means in plain English. Some tools, such as DISM, report "The operation
// completed successfully" whether or not they found damage, so the exit code
// alone does not tell the user what happened.
type Finding struct {
	Phrase  string // printed by the program, such as "The component store is repairable"
	Meaning string // shown to the user and written to the log
	Good    bool   // true when nothing is wrong, or the problem was fixed

	// ExitCode, when set, also matches a run that ended with this code, such
	// as winget's 0x8A15010C for "you cancelled". Unlike Phrase, it works in
	// every Windows language.
	ExitCode uint32
}

// Command returns the step's program and arguments for the runner.
func (s Step) Command() runner.Command {
	return runner.Command{Program: s.Program, Args: s.Args}
}

// Meaning explains in plain English what a run found, using the step's
// Findings. It returns "" when the step has no Findings, or when the program
// did not run to the end.
func (s Step) Meaning(result runner.Result) string {
	if finding, ok := s.finding(result); ok {
		return finding.Meaning
	}
	if s.ExitZeroIsGood && result.Outcome == runner.Finished {
		if s.Done != "" {
			return s.Done
		}
		return "Done."
	}
	if s.ExitZeroIsGood && result.Outcome == runner.Failed {
		if s.NotDone != "" {
			return s.NotDone + " (Exit code " + result.ExitCodeText() + ".)"
		}
		return "It did not work (exit code " + result.ExitCodeText() + "). The details are in this session's log."
	}
	if len(s.Findings) == 0 || !ranToTheEnd(result) {
		return ""
	}
	return "FMOS could not tell from the output what was found. Read the output below."
}

// Good reports whether a run ended with one of the step's good Findings. A
// run that FMOS cannot explain is never called good.
func (s Step) Good(result runner.Result) bool {
	if finding, ok := s.finding(result); ok {
		return finding.Good
	}
	return s.ExitZeroIsGood && result.Outcome == runner.Finished
}

// finding returns the first of the step's Findings that the output contains.
func (s Step) finding(result runner.Result) (Finding, bool) {
	if !ranToTheEnd(result) {
		return Finding{}, false
	}
	for _, finding := range s.Findings {
		byCode := finding.ExitCode != 0 && uint32(result.ExitCode) == finding.ExitCode
		byPhrase := finding.Phrase != "" && outputContains(result.Output, finding.Phrase)
		if byCode || byPhrase {
			return finding, true
		}
	}
	return Finding{}, false
}

// ranToTheEnd reports whether the program ran until it exited by itself.
func ranToTheEnd(result runner.Result) bool {
	return result.Outcome == runner.Finished || result.Outcome == runner.Failed
}

// outputContains reports whether any line contains phrase, ignoring case.
func outputContains(output []string, phrase string) bool {
	phrase = strings.ToLower(phrase)
	for _, line := range output {
		if strings.Contains(strings.ToLower(line), phrase) {
			return true
		}
	}
	return false
}

// ContinueAfter reports whether the action should go on to its next step
// after this result. A check runs every step, so the user sees everything it
// found. A repair stops as soon as a step does not give a good result,
// because the later steps depend on it (SFC repairs from the files DISM
// repairs), unless the step is marked KeepGoing. Nothing goes on after the
// user stops a run.
func (a Action) ContinueAfter(step Step, result runner.Result) bool {
	if result.Outcome == runner.Stopped {
		return false
	}
	if a.ChangesSystem && !a.Independent && !step.KeepGoing {
		return step.Good(result)
	}
	return true
}

// HasFindings reports whether any step can explain its results, so FMOS can
// give an overall verdict.
func (a Action) HasFindings() bool {
	for _, step := range a.Steps {
		if len(step.Findings) > 0 {
			return true
		}
	}
	return false
}

// HasKeepGoing reports whether any step is marked KeepGoing, so the review
// screen does not claim that each step depends on the one before it.
func (a Action) HasKeepGoing() bool {
	for _, step := range a.Steps {
		if step.KeepGoing {
			return true
		}
	}
	return false
}

// NeedsReview reports whether FMOS must show the review screen and wait for
// the user to confirm before running the action. Read-only actions that need
// nothing special run right away.
func (a Action) NeedsReview(isAdmin bool) bool {
	return a.ChangesSystem || (a.NeedsAdmin && !isAdmin)
}

// Find returns the action with the given ID.
func Find(id string) (Action, bool) {
	for _, action := range all() {
		if action.ID == id {
			return action, true
		}
	}
	return Action{}, false
}

// InSection returns the actions in one menu section, in display order.
func InSection(section string) []Action {
	var found []Action
	for _, action := range all() {
		if action.Section == section {
			found = append(found, action)
		}
	}
	return found
}
