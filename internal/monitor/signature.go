package monitor

import (
	"strconv"
	"strings"
)

// Signature is what Windows says about a program file's digital signature,
// which shows who made the program and that nobody changed it since.
type Signature struct {
	Status string // such as "Valid", "NotSigned", or "HashMismatch"; "" when it was not checked
	Signer string // such as "Microsoft Windows"; "" when there is no signature
}

// Valid reports whether the file has a valid signature.
func (s Signature) Valid() bool {
	return s.Status == "Valid"
}

// signaturePrefix starts each result line of the signature check.
const signaturePrefix = "FMOS signature|"

// ParseSignatures reads the signature check's output: one result per path,
// in the order the paths were given. A path without a result line keeps an
// empty Status.
func ParseSignatures(output []string, count int) []Signature {
	results := make([]Signature, count)
	for _, line := range output {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), signaturePrefix)
		if !ok {
			continue
		}
		parts := strings.SplitN(rest, "|", 3)
		if len(parts) != 3 {
			continue
		}
		index, err := strconv.Atoi(parts[0])
		if err != nil || index < 0 || index >= count {
			continue
		}
		results[index] = Signature{Status: parts[1], Signer: strings.TrimSpace(parts[2])}
	}
	return results
}

// inFolder reports whether path is inside folder, ignoring case.
func inFolder(path, folder string) bool {
	if folder == "" {
		return false
	}
	folder = strings.TrimRight(strings.ToLower(folder), `\/`) + `\`
	return strings.HasPrefix(strings.ToLower(path), folder)
}

// inUserOrTempFolder reports whether a program runs from a place where
// programs do not need Administrator to be put: the user's AppData or a
// Temp folder. Most programs there are fine (many apps install themselves
// there), but it is also where unwanted programs usually hide.
func inUserOrTempFolder(path string) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, `\appdata\`) || strings.Contains(lower, `\temp\`)
}

// Advice explains in plain English what to make of a busy program, from
// where it runs and its signature. It never says whether something is a
// virus: FMOS cannot know that.
func Advice(program Program, signature Signature, windowsFolder string) string {
	switch {
	case program.Path == "":
		return "FMOS could not read where this program is. It is usually part of Windows. " +
			"Restart FMOS as Administrator to see more."
	case signature.Status == "" || signature.Status == "Unreadable":
		return "FMOS could not check this program's signature. The file may have been " +
			"removed or updated since it ran."
	case signature.Valid() && inFolder(program.Path, windowsFolder) &&
		strings.Contains(strings.ToLower(signature.Signer), "microsoft"):
		return "Part of Windows, signed by " + signature.Signer + ". This is normal: Windows " +
			"does maintenance work like this, often while the PC is idle."
	case signature.Valid():
		return "Signed by " + signature.Signer + ", so it comes from that company and has " +
			"not been changed. If you do not recognize it, look up its name."
	case signature.Status == "HashMismatch":
		return "This program's signature does not match the file, which means the file was " +
			"changed after it was signed. That deserves a closer look: run Quick virus scan " +
			"(Tools > Viruses), and ask the person helping you."
	case inUserOrTempFolder(program.Path) && program.BusyAwaySamples > 0:
		return "Not signed, running from a user or Temp folder, and busy while you were away. " +
			"That deserves a closer look: if you do not recognize it, run Quick virus scan " +
			"(Tools > Viruses) and ask the person helping you."
	default:
		return "Not signed. Many small or older programs are not signed, so this alone is not " +
			"a problem. If you do not recognize it, look up its name or run Quick virus scan."
	}
}
