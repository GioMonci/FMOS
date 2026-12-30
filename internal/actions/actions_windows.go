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
			Group:   "Windows files",
			Name:    "Scan Windows for damage",
			Description: "Checks Windows' files for damage. Changes nothing. Takes " +
				"about 5 to 20 minutes, and Esc stops it.",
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
			Group:   "Windows files",
			Name:    "Fix Windows files",
			Description: "Repairs damaged Windows files with Windows' own tools. Needs " +
				"internet. Takes about 20 to 60 minutes and cannot be stopped halfway. " +
				"It may sit at the same percentage for a long time; that is normal.",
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
			ID:      "drive-health",
			Section: "os-repair",
			Group:   "Drives",
			Name:    "Check drive health",
			Description: "Asks Windows whether your drives (hard drives and SSDs) " +
				"report any hardware problems. Changes nothing, and takes a few seconds.",
			Steps: []Step{{
				Name:     "Drive health",
				Program:  powerShell(),
				Label:    "PowerShell: Get-PhysicalDisk (a fixed, read-only script)",
				Args:     []string{"-NoProfile", "-NonInteractive", "-Command", driveHealthScript},
				Findings: driveHealthFindings(),
			}},
			AllGood: "All good! Every drive reports that it is healthy.",
			NotAllGood: "Something needs attention (see below). FMOS did not " +
				"change anything.",
		},
		{
			ID:      "scan-drive",
			Section: "os-repair",
			Group:   "Drives",
			Name:    "Scan drive " + systemDrive() + " for errors",
			Description: "Checks drive " + systemDrive() + " (where Windows is) for " +
				"file system errors, such as damaged folders or lost space. Only " +
				"reads, and fixes nothing. Takes about 1 to 15 minutes, and Esc stops it.",
			Steps: []Step{{
				Name:     "CHKDSK scan",
				Program:  system32("chkdsk.exe"),
				Args:     []string{systemDrive()},
				Findings: chkdskFindings(),
			}},
			NeedsAdmin: true,
			AllGood:    "All good! Drive " + systemDrive() + " has no file system errors.",
			NotAllGood: "Something needs attention (see below). FMOS did not " +
				"change anything.",
		},
		installAppsEntry(),
		updateAppsEntry(),
		{
			ID:      "store-updates",
			Section: "tools",
			Group:   "Apps",
			Name:    "Update Store apps",
			Description: "Opens the Microsoft Store's page for app updates. Apps that came " +
				"from the Store, such as Photos, Calculator, and many games, update there " +
				"instead of through winget. Click \"Check for updates\" on that page. FMOS " +
				"does not install anything itself.",
			Link: "ms-windows-store://downloadsandupdates",
			Opened: "Opened the Microsoft Store. Click \"Check for updates\" (\"Get updates\" " +
				"in older versions of the Store) to update your Store apps. If Windows asks " +
				"which app to open it with instead, the Microsoft Store is not installed " +
				"on this PC.",
			NeedsInternet: true,
		},
		windowsUpdateEntry(),
		optionalUpdatesEntry(),
		checkDriversEntry(),
		graphicsAppEntry(),
		defenderStatusEntry(),
		defenderScanEntry(false),
		defenderScanEntry(true),
		monitorEntry(),
		connectionOverviewEntry(),
		{
			ID:      "network-details",
			Section: "network",
			Group:   "Connection",
			Name:    "Show network details",
			Description: "Lists your network adapters with their IP addresses, " +
				"gateway, and DNS servers. It only reads information and changes nothing.",
			Steps: []Step{{
				Name:    "ipconfig",
				Program: system32("ipconfig.exe"),
				Args:    []string{"/all"},
			}},
		},
		latencyCheckEntry(),
		speedTestEntry(),
		networkDevicesEntry(),
		networkUsageEntry(),
		resourceMonitorEntry(),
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

// driveHealthScript lists each physical drive with the health Windows reports
// for it, then ends with one "FMOS result:" line that driveHealthFindings
// reads. FMOS writes that line itself, so the Findings do not depend on how
// PowerShell formats its output.
const driveHealthScript = `$ErrorActionPreference = 'Stop'
$disks = @(Get-PhysicalDisk | Sort-Object DeviceId)
foreach ($d in $disks) {
  '{0}: {1}, {2} GB, health {3}, status {4}' -f $d.FriendlyName, $d.MediaType, [math]::Round($d.Size / 1GB), $d.HealthStatus, ($d.OperationalStatus -join ', ')
}
$health = @($disks | ForEach-Object { [string]$_.HealthStatus })
if ($disks.Count -eq 0) { 'FMOS result: no drives found' }
elseif ($health -contains 'Unhealthy') { 'FMOS result: a drive is failing' }
elseif ($health -contains 'Warning') { 'FMOS result: a drive has a warning' }
elseif (@($health | Where-Object { $_ -ne 'Healthy' }).Count -gt 0) { 'FMOS result: a drive has unknown health' }
else { 'FMOS result: all drives healthy' }`

// driveHealthFindings lists the "FMOS result:" lines driveHealthScript
// prints, worst first.
func driveHealthFindings() []Finding {
	return []Finding{
		{
			Phrase: "FMOS result: a drive is failing",
			Meaning: "A drive reports that it is failing. Back up your important " +
				"files right away, then ask the person helping you about replacing " +
				"the drive. Repair tools cannot fix a failing drive.",
		},
		{
			Phrase: "FMOS result: a drive has a warning",
			Meaning: "A drive reports a warning, which can be an early sign of " +
				"failure. Back up your important files soon, and ask the person " +
				"helping you to look at this session's log.",
		},
		{
			Phrase: "FMOS result: a drive has unknown health",
			Meaning: "Windows does not know the health of at least one drive. This " +
				"is common for USB drives and some RAID setups, and is not a sign of " +
				"a problem by itself.",
		},
		{
			Phrase:  "FMOS result: no drives found",
			Meaning: "Windows did not list any drives, so FMOS could not check them.",
		},
		{
			Phrase:  "FMOS result: all drives healthy",
			Meaning: "Every drive reports that it is healthy.",
			Good:    true,
		},
	}
}

// chkdskFindings lists what a read-only "chkdsk <drive>:" can report.
// CHKDSK has no option for English output, so on other Windows languages
// none of these match, and FMOS says it could not tell what was found.
func chkdskFindings() []Finding {
	problems := "Found file system errors on drive " + systemDrive() + ". FMOS " +
		"did not fix them. Windows fixes them with \"chkdsk " + systemDrive() +
		" /f\", which, for the drive Windows is on, runs at the next restart " +
		"before Windows starts. It can take a long time, and it may move " +
		"damaged files to a hidden folder. Back up your important files first, " +
		"and ask the person helping you before running it."
	return []Finding{
		{
			Phrase:  "found problems",
			Meaning: problems,
		},
		{
			Phrase:  "cannot continue in read-only mode",
			Meaning: problems,
		},
		{
			Phrase:  "Access Denied",
			Meaning: "CHKDSK needs Administrator permissions. Restart FMOS as Administrator and try again.",
		},
		{
			Phrase: "Cannot open volume",
			Meaning: "CHKDSK could not open the drive, maybe because another " +
				"program is using it. Restart your computer and try again.",
		},
		{
			Phrase:  "found no problems",
			Meaning: "No file system errors found.",
			Good:    true,
		},
	}
}

// systemDrive returns the drive Windows is on, such as "C:".
func systemDrive() string {
	windowsFolder, err := platform.WindowsFolder()
	if err != nil {
		return "C:"
	}
	if drive := filepath.VolumeName(windowsFolder); drive != "" {
		return drive
	}
	return "C:"
}

// powerShell returns the full path of the built-in Windows PowerShell.
func powerShell() string {
	return system32(filepath.Join("WindowsPowerShell", "v1.0", "powershell.exe"))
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
