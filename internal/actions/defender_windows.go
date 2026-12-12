package actions

import (
	"path/filepath"
	"strings"

	"github.com/GioMonci/FMOS/internal/platform"
)

// defenderStatusEntry is the "Check virus protection" menu entry: which
// antivirus is in charge, how old Microsoft Defender's virus definitions
// are, and when it last scanned. It only reads.
func defenderStatusEntry() Action {
	return Action{
		ID:      "defender-status",
		Section: "tools",
		Group:   "Viruses",
		Name:    "Check virus protection",
		Description: "Shows whether Microsoft Defender or another antivirus app is " +
			"protecting this PC, how old its virus definitions are, and when it last " +
			"scanned. Changes nothing, and takes a few seconds.",
		Steps: []Step{{
			Name:     "Virus protection",
			Program:  powerShell(),
			Label:    "PowerShell: Get-MpComputerStatus (a fixed, read-only script)",
			Args:     []string{"-NoProfile", "-NonInteractive", "-Command", defenderStatusScript},
			Findings: defenderStatusFindings(),
		}},
		AllGood:    "All good! This PC's antivirus protection is on.",
		NotAllGood: "Something needs attention (see below). FMOS did not change anything.",
	}
}

// defenderScanEntry is the "Quick virus scan" or "Full virus scan" menu
// entry. It checks that Microsoft Defender is the antivirus in charge (FMOS
// never overrides another antivirus app), updates the virus definitions,
// scans, and then reads what Defender found. Defender itself decides what
// to do with a threat, by its own settings, so this changes the system.
func defenderScanEntry(full bool) Action {
	kind, scanType := "Quick", "1"
	id, name := "defender-quick-scan", "Quick virus scan"
	description := "Updates Microsoft Defender's virus definitions, then scans the " +
		"places viruses usually hide, such as running programs and startup " +
		"folders. Takes about 2 to 15 minutes and cannot be stopped halfway."
	notes := defenderScanNotes()
	if full {
		kind, scanType = "Full", "2"
		id, name = "defender-full-scan", "Full virus scan"
		description = "Updates Microsoft Defender's virus definitions, then scans every " +
			"file on every drive. Takes an hour or more on most PCs and cannot be " +
			"stopped halfway, so start it when FMOS can stay open."
		notes = append(notes, "A full scan can take several hours. FMOS cannot be "+
			"closed until it finishes, but you can keep using your computer (it may be "+
			"slower).")
	}
	return Action{
		ID:          id,
		Section:     "tools",
		Group:       "Viruses",
		Name:        name,
		Description: description + " Defender may quarantine or remove what it finds.",
		Steps: []Step{
			{
				Name:     "Check Microsoft Defender",
				Program:  powerShell(),
				Label:    "PowerShell: Get-MpComputerStatus (a fixed, read-only script)",
				Args:     []string{"-NoProfile", "-NonInteractive", "-Command", defenderStatusScript},
				Findings: defenderReadyFindings(),
			},
			{
				Name:           "Update virus definitions",
				Program:        mpCmdRun(),
				Args:           []string{"-SignatureUpdate"},
				ExitZeroIsGood: true,
				Done:           "Virus definitions are up to date.",
				NotDone: "Could not update the virus definitions, so the scan uses the " +
					"ones Defender already has. Check that you are connected to the " +
					"internet, or run Windows Update later.",
				KeepGoing: true,
			},
			{
				Name:           kind + " scan",
				Program:        mpCmdRun(),
				Args:           []string{"-Scan", "-ScanType", scanType},
				ExitZeroIsGood: true,
				Done:           "The scan finished.",
				NotDone:        "The scan did not finish. The results step below says what Defender recorded.",
				KeepGoing:      true,
				Findings: []Finding{{
					ExitCode: 2,
					Meaning: "Defender found something it did not remove, or the scan " +
						"ran into a problem. The results step below says which.",
				}},
			},
			{
				Name:     "Results",
				Program:  powerShell(),
				Label:    "PowerShell: Get-MpThreatDetection (a fixed, read-only script)",
				Args:     []string{"-NoProfile", "-NonInteractive", "-Command", strings.ReplaceAll(defenderResultsScript, "KIND", kind)},
				Findings: defenderResultsFindings(),
			},
		},
		Notes:         notes,
		NeedsAdmin:    true,
		ChangesSystem: true,
		NeedsInternet: true,
		AllGood:       "All good! The scan found no threats.",
		NotAllGood: "Something needs attention (see each step below). FMOS itself " +
			"changed nothing; anything Defender did is listed in Windows Security > " +
			"Virus & threat protection > Protection history.",
	}
}

// defenderScanNotes are what the review screen says before either scan.
func defenderScanNotes() []string {
	return []string{
		"Microsoft Defender may quarantine or remove anything it finds, depending on " +
			"its settings. Quarantined files can be restored in Windows Security > " +
			"Virus & threat protection > Protection history.",
		"If another antivirus app is in charge, FMOS stops after the first step and " +
			"does not ask Defender to scan. If the definitions update fails, FMOS " +
			"still scans with the definitions Defender already has.",
	}
}

// mpCmdRun returns the full path of Microsoft Defender's command-line tool.
// If the Program Files folder is unknown, it returns only the name, which the
// runner reports as "not found" instead of searching PATH.
func mpCmdRun() string {
	programFiles, err := platform.ProgramFilesFolder()
	if err != nil {
		return "MpCmdRun.exe"
	}
	return filepath.Join(programFiles, "Windows Defender", "MpCmdRun.exe")
}

// defenderStatusScript lists the antivirus apps Windows knows about and
// Microsoft Defender's state, then ends with one "FMOS result:" line that
// defenderStatusFindings and defenderReadyFindings read. Defender is in
// charge only when it runs in its normal mode; when another antivirus app is
// on, Defender is off or in passive mode. The antivirus list
// (SecurityCenter2) is missing on Windows Server, so it is optional.
const defenderStatusScript = `$ErrorActionPreference = 'Stop'
function Format-FmosDate($d) { if ($d -and $d.Year -gt 1601) { $d.ToString('yyyy-MM-dd HH:mm') } else { 'never' } }
$others = @()
try {
  foreach ($p in @(Get-CimInstance -Namespace root/SecurityCenter2 -ClassName AntiVirusProduct)) {
    $on = (($p.productState -shr 12) -band 0xF) -eq 1
    $state = 'turned off or expired'
    if ($on) { $state = 'turned on' }
    'Antivirus app: {0}, {1}' -f $p.displayName, $state
    if ($on -and $p.pathToSignedProductExe -notlike 'windowsdefender*') { $others += $p.displayName }
  }
} catch { 'Windows did not say which antivirus apps are installed.' }
$s = $null
try { $s = Get-MpComputerStatus } catch { 'Microsoft Defender did not answer: it is not running.' }
$threats = @()
try { $threats = @(Get-MpThreat | Where-Object { $_.IsActive }) } catch { }
$passive = $false
$inCharge = $false
if ($s) {
  $mode = [string]$s.AMRunningMode
  $passive = $mode -like '*Passive*' -or $mode -eq 'EDR Block Mode'
  $inCharge = $s.AMServiceEnabled -and $s.AntivirusEnabled -and $mode -eq 'Normal'
  $rt = 'off'
  if ($s.RealTimeProtectionEnabled) { $rt = 'on' }
  if ($inCharge) { 'Microsoft Defender: on and in charge, real-time protection {0}' -f $rt }
  else { 'Microsoft Defender: not in charge (mode: {0})' -f $mode }
  'Virus definitions: updated {0} ({1} days ago)' -f (Format-FmosDate $s.AntivirusSignatureLastUpdated), $s.AntivirusSignatureAge
  'Last quick scan: {0}' -f (Format-FmosDate $s.QuickScanEndTime)
  'Last full scan: {0}' -f (Format-FmosDate $s.FullScanEndTime)
}
foreach ($t in $threats) { 'Threat not removed: {0}' -f $t.ThreatName }
if ($passive -or (-not $inCharge -and $others.Count -gt 0)) {
  $who = 'an app Windows did not name'
  if ($others.Count -gt 0) { $who = $others -join ', ' }
  'In charge instead: ' + $who
  'FMOS result: another antivirus is in charge'
}
elseif (-not $inCharge) { 'FMOS result: defender is not running' }
elseif ($threats.Count -gt 0) { 'FMOS result: threats need attention' }
elseif (-not $s.RealTimeProtectionEnabled) { 'FMOS result: real-time protection is off' }
elseif ($s.AntivirusSignatureAge -gt 7) { 'FMOS result: virus definitions are out of date' }
else { 'FMOS result: defender is protecting this PC' }`

// defenderStatusFindings lists the "FMOS result:" lines defenderStatusScript
// prints, worst first, for "Check virus protection".
func defenderStatusFindings() []Finding {
	return []Finding{
		{
			Phrase: "FMOS result: defender is not running",
			Meaning: "Microsoft Defender is not running, and Windows does not list " +
				"another antivirus app that is on, so this PC may not be protected. " +
				"Open Windows Security (Start menu > Windows Security) > Virus & threat " +
				"protection to see why, or ask the person helping you.",
		},
		{
			Phrase: "FMOS result: threats need attention",
			Meaning: "Microsoft Defender lists threats it has not removed (named above). " +
				"Open Windows Security > Virus & threat protection > Protection history " +
				"to choose what to do, or run \"Full virus scan\".",
		},
		{
			Phrase: "FMOS result: real-time protection is off",
			Meaning: "Real-time protection is off, so Defender does not block threats as " +
				"they arrive. Turn it on in Windows Security > Virus & threat protection " +
				"> Manage settings. FMOS does not change it for you.",
		},
		{
			Phrase: "FMOS result: virus definitions are out of date",
			Meaning: "Microsoft Defender's virus definitions are more than a week old. " +
				"\"Quick virus scan\" updates them first, or run Windows Update.",
		},
		{
			Phrase: "FMOS result: another antivirus is in charge",
			Meaning: "Another antivirus app (named above) is protecting this PC instead " +
				"of Microsoft Defender. That is fine, and FMOS does not change it. Use " +
				"that app to scan for viruses.",
			Good: true,
		},
		{
			Phrase:  "FMOS result: defender is protecting this PC",
			Meaning: "Microsoft Defender is on and protecting this PC.",
			Good:    true,
		},
	}
}

// defenderReadyFindings reads the same "FMOS result:" lines as the first
// step of a scan. Here another antivirus in charge is not good, so the scan
// stops: FMOS never overrides another antivirus app.
func defenderReadyFindings() []Finding {
	return []Finding{
		{
			Phrase: "FMOS result: another antivirus is in charge",
			Meaning: "Another antivirus app (named above) is in charge of protecting " +
				"this PC, so FMOS did not ask Microsoft Defender to scan. Use that app " +
				"to scan for viruses instead.",
		},
		{
			Phrase: "FMOS result: defender is not running",
			Meaning: "Microsoft Defender is not running, so it cannot scan. Open Windows " +
				"Security (Start menu > Windows Security) > Virus & threat protection " +
				"to see why.",
		},
		{
			Phrase: "FMOS result: threats need attention",
			Meaning: "Microsoft Defender is ready to scan. It already lists threats it " +
				"has not removed; the results step shows them.",
			Good: true,
		},
		{
			Phrase: "FMOS result: real-time protection is off",
			Meaning: "Microsoft Defender is ready to scan. Its real-time protection is " +
				"off, though, so it does not block threats as they arrive. Turn it on in " +
				"Windows Security > Virus & threat protection > Manage settings.",
			Good: true,
		},
		{
			Phrase: "FMOS result: virus definitions are out of date",
			Meaning: "Microsoft Defender is ready to scan. Its virus definitions are " +
				"out of date, so FMOS updates them next.",
			Good: true,
		},
		{
			Phrase:  "FMOS result: defender is protecting this PC",
			Meaning: "Microsoft Defender is on and ready to scan.",
			Good:    true,
		},
	}
}

// defenderResultsScript reads what the scan that just ran found, then ends
// with one "FMOS result:" line that defenderResultsFindings reads. KIND is
// replaced with Quick or Full. A detection belongs to this scan when it was
// first seen after the scan started. A scan that finished more than 15
// minutes ago is not the one FMOS just ran, so it does not count. The
// status numbers are Defender's ThreatStatusID values.
const defenderResultsScript = `$ErrorActionPreference = 'Stop'
function Format-FmosDate($d) { if ($d -and $d.Year -gt 1601) { $d.ToString('yyyy-MM-dd HH:mm') } else { 'never' } }
$s = Get-MpComputerStatus
$start = $s.KINDScanStartTime
$end = $s.KINDScanEndTime
'KIND scan: last started {0}, last finished {1}' -f (Format-FmosDate $start), (Format-FmosDate $end)
'Virus definitions: updated {0}' -f (Format-FmosDate $s.AntivirusSignatureLastUpdated)
$status = @{
  0 = 'status unknown'; 1 = 'found, not dealt with yet'; 2 = 'cleaned'; 3 = 'quarantined'
  4 = 'removed'; 5 = 'allowed'; 6 = 'blocked'; 102 = 'quarantine failed'
  103 = 'removal failed'; 104 = 'allow failed'; 105 = 'abandoned'; 107 = 'block failed'
}
$dealtWith = @(2, 3, 4, 5, 6)
$names = @{}
foreach ($t in @(Get-MpThreat)) { $names[[string]$t.ThreatID] = $t.ThreatName }
$found = @()
if ($start) { $found = @(Get-MpThreatDetection | Where-Object { $_.InitialDetectionTime -ge $start }) }
$open = 0
foreach ($d in $found) {
  $name = $names[[string]$d.ThreatID]
  if (-not $name) { $name = 'threat ' + $d.ThreatID }
  $code = [int]$d.ThreatStatusID
  $what = $status[$code]
  if (-not $what) { $what = 'status ' + $code }
  if ($dealtWith -notcontains $code) { $open++ }
  $where = (@($d.Resources | Select-Object -First 3) -replace '^[a-zA-Z]+:_', '') -join '; '
  'Found: {0}, {1}, in {2}' -f $name, $what, $where
}
$active = @(Get-MpThreat | Where-Object { $_.IsActive })
foreach ($t in $active) { 'Not removed yet: {0}' -f $t.ThreatName }
$finished = $start -and $end -and $end -ge $start -and $end -ge (Get-Date).AddMinutes(-15)
if (-not $finished) { 'FMOS result: the scan did not finish' }
elseif ($active.Count -gt 0 -or $open -gt 0) { 'FMOS result: threats were not removed' }
elseif ($found.Count -gt 0) { 'FMOS result: threats were found and dealt with' }
else { 'FMOS result: no threats found' }`

// defenderResultsFindings lists the "FMOS result:" lines
// defenderResultsScript prints, worst first.
func defenderResultsFindings() []Finding {
	return []Finding{
		{
			Phrase: "FMOS result: the scan did not finish",
			Meaning: "Defender has no record of this scan finishing, so FMOS cannot say " +
				"what it found. Check Windows Security > Virus & threat protection, or " +
				"try the scan again.",
		},
		{
			Phrase: "FMOS result: threats were not removed",
			Meaning: "Defender found threats it has not removed (named above). Open " +
				"Windows Security > Virus & threat protection > Protection history and " +
				"choose what to do; Defender may ask for a restart or a full scan to " +
				"finish. If you are unsure, ask the person helping you.",
		},
		{
			Phrase: "FMOS result: threats were found and dealt with",
			Meaning: "Defender found threats and dealt with them (listed above). " +
				"Quarantined files can be restored, or removed for good, in Windows " +
				"Security > Virus & threat protection > Protection history.",
		},
		{
			Phrase:  "FMOS result: no threats found",
			Meaning: "The scan found no threats.",
			Good:    true,
		},
	}
}
