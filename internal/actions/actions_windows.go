package actions

import (
	"path/filepath"

	"github.com/GioMonci/FMOS/internal/platform"
)

func all() []Action {
	return []Action{
		{
			ID:      "scan-windows",
			Section: "os-repair",
			Name:    "Scan Windows for damage",
			Description: "Checks Windows' files for damage with three of Windows' own " +
				"checks: a quick DISM check and a full DISM scan of Windows' repair " +
				"files (the component store), then an SFC check of the system files " +
				"your computer is running. Takes about 5 to 20 minutes. It does not " +
				"repair or change anything, and you can stop it with Esc.",
			Steps: []Step{
				{
					Name:     "DISM quick check",
					Program:  system32("Dism.exe"),
					Args:     dismArgs("/CheckHealth"),
					Findings: dismCheckFindings("Windows has not recorded any damage in its repair files."),
				},
				{
					Name:     "DISM full scan",
					Program:  system32("Dism.exe"),
					Args:     dismArgs("/ScanHealth"),
					Findings: dismCheckFindings("No damage found in Windows' repair files."),
				},
				{
					Name:     "SFC check",
					Program:  system32("sfc.exe"),
					Args:     []string{"/verifyonly"},
					Findings: sfcCheckFindings(),
				},
			},
			NeedsAdmin: true,
			AllGood: "All good! None of the three checks found damaged Windows " +
				"files, so there is nothing to fix.",
			NotAllGood: "Something needs attention (see each check below). FMOS did " +
				"not change anything. If a check found damage, choose \"Fix Windows " +
				"files\" next.",
		},
		{
			ID:      "fix-windows",
			Section: "os-repair",
			Name:    "Fix Windows files",
			Description: "Repairs damaged Windows files with Windows' own tools. First " +
				"DISM repairs Windows' repair files (the component store), downloading " +
				"good copies from Windows Update, so it needs internet. Then SFC " +
				"replaces damaged system files with good copies from that store. Takes " +
				"about 20 to 60 minutes, and DISM can sit at the same percentage for a " +
				"long time. That is normal. It cannot be stopped halfway. If DISM does " +
				"not succeed, FMOS does not run SFC, because SFC needs DISM's good copies.",
			Steps: []Step{
				{
					Name:     "DISM repair",
					Program:  system32("Dism.exe"),
					Args:     dismArgs("/RestoreHealth"),
					Findings: restoreHealthFindings(),
				},
				{
					Name:     "SFC repair",
					Program:  system32("sfc.exe"),
					Args:     []string{"/scannow"},
					Findings: sfcRepairFindings(),
				},
			},
			NeedsAdmin:     true,
			ChangesSystem:  true,
			MayNeedRestart: true,
			NeedsInternet:  true,
			AllGood: "Done. Windows reports that its files are healthy now (anything " +
				"damaged was repaired). To confirm, restart your computer, then run " +
				"\"Scan Windows for damage\".",
			NotAllGood: "The repair did not fully succeed. See each step below for " +
				"what to try next. If it keeps failing, send this session's log to " +
				"the person helping you.",
		},
		{
			ID:      "network-details",
			Section: "network",
			Name:    "Show network details",
			Description: "Lists your network adapters with their IP addresses, " +
				"gateway, and DNS servers. It only reads information and changes nothing.",
			Steps: []Step{{
				Name:    "ipconfig",
				Program: system32("ipconfig.exe"),
				Args:    []string{"/all"},
			}},
		},
	}
}

// dismArgs returns the arguments for a DISM component store command, such as
// "/ScanHealth". "/English" keeps DISM's output in English on every Windows
// language, so FMOS can read what it found.
func dismArgs(command string) []string {
	return []string{"/Online", "/English", "/Cleanup-Image", command}
}

// dismCheckFindings lists what DISM's read-only checks can report. Only the
// healthy result differs between the quick check and the full scan.
func dismCheckFindings(healthy string) []Finding {
	return []Finding{
		{
			Phrase:  "No component store corruption detected",
			Meaning: healthy,
			Good:    true,
		},
		{
			Phrase:  "The component store is repairable",
			Meaning: "Found damage in Windows' repair files. \"Fix Windows files\" can repair it.",
		},
		{
			Phrase: "The component store cannot be repaired",
			Meaning: "Found damage in Windows' repair files that Windows cannot " +
				"repair by itself. Send this session's log to the person helping you.",
		},
	}
}

// sfcCheckFindings lists what "sfc /verifyonly" can report. SFC has no
// option for English output, so on other Windows languages none of these
// match, and FMOS says it could not tell what was found.
func sfcCheckFindings() []Finding {
	findings := []Finding{
		{
			Phrase:  "did not find any integrity violations",
			Meaning: "No damaged system files found.",
			Good:    true,
		},
		{
			Phrase:  "found integrity violations",
			Meaning: "Found damaged system files. \"Fix Windows files\" can repair them.",
		},
	}
	return append(findings, sfcProblemFindings()...)
}

// sfcRepairFindings lists what "sfc /scannow" can report. Like the check,
// these only match when Windows is in English.
func sfcRepairFindings() []Finding {
	findings := []Finding{
		{
			Phrase:  "did not find any integrity violations",
			Meaning: "No damaged system files found, so nothing needed repairing.",
			Good:    true,
		},
		{
			Phrase:  "found corrupt files and successfully repaired them",
			Meaning: "Found damaged system files and repaired them. Restart your computer to finish.",
			Good:    true,
		},
		{
			Phrase: "found corrupt files but was unable to fix some of them",
			Meaning: "Found damaged system files but could not repair all of them. " +
				"Restart your computer and run \"Fix Windows files\" again. If it " +
				"still fails, send this session's log to the person helping you.",
		},
	}
	return append(findings, sfcProblemFindings()...)
}

// sfcProblemFindings lists the reasons SFC can give for not checking at all.
// Both the check and the repair can print these.
func sfcProblemFindings() []Finding {
	return []Finding{
		{
			Phrase: "system repair pending which requires reboot",
			Meaning: "Windows is waiting to finish an earlier repair. Restart your " +
				"computer, then run this again.",
		},
		{
			Phrase: "could not perform the requested operation",
			Meaning: "SFC could not run. Restart your computer and try again. If it " +
				"keeps happening, send this session's log to the person helping you.",
		},
		{
			Phrase: "could not start the repair service",
			Meaning: "SFC could not start the Windows service it needs. Restart your " +
				"computer and try again.",
		},
	}
}

// restoreHealthFindings lists what "DISM /RestoreHealth" can report. The
// failures come first, and one of them matches any DISM error, so a failed
// repair is never reported as a success.
func restoreHealthFindings() []Finding {
	return []Finding{
		{
			Phrase: "The source files could not be",
			Meaning: "DISM could not get the good copies it needs from Windows " +
				"Update, so nothing was repaired. Check that you are connected to the " +
				"internet, run Windows Update (Settings > Windows Update), restart " +
				"your computer, and try again.",
		},
		{
			Phrase: "The component store cannot be repaired",
			Meaning: "DISM found damage that Windows cannot repair by itself. Send " +
				"this session's log to the person helping you.",
		},
		{
			Phrase: "Error:",
			Meaning: "DISM could not complete the repair. This may happen when " +
				"Windows Update is unavailable or busy installing updates. Restart " +
				"your computer and try again.",
		},
		{
			Phrase:  "The restore operation completed successfully",
			Meaning: "Windows' repair files are healthy now (anything damaged was repaired).",
			Good:    true,
		},
	}
}

// system32 returns the full path of a built-in Windows tool. If the Windows
// folder is unknown, it returns only the name, which the runner reports as
// "not found" instead of searching PATH.
func system32(name string) string {
	windowsFolder, err := platform.WindowsFolder()
	if err != nil {
		return name
	}
	return filepath.Join(windowsFolder, "System32", name)
}
