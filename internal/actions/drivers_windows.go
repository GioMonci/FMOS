package actions

// checkDriversEntry is the "Check drivers" menu entry: devices Windows reports
// a problem with, and the graphics drivers' versions and dates. It only
// reads. FMOS never uninstalls, rolls back, or changes drivers.
func checkDriversEntry() Action {
	return Action{
		ID:      "check-drivers",
		Section: "tools",
		Group:   "Drivers",
		Name:    "Check drivers",
		Description: "Lists devices that Windows reports a problem with, such as a " +
			"missing driver, and shows your graphics drivers' versions and dates. " +
			"Changes nothing, and takes a few seconds.",
		Steps: []Step{
			{
				Name:     "Devices with problems",
				Program:  powerShell(),
				Label:    "PowerShell: Win32_PnPEntity (a fixed, read-only script)",
				Args:     []string{"-NoProfile", "-NonInteractive", "-Command", problemDevicesScript},
				Findings: problemDevicesFindings(),
			},
			{
				Name:     "Graphics drivers",
				Program:  powerShell(),
				Label:    "PowerShell: Win32_VideoController (a fixed, read-only script)",
				Args:     []string{"-NoProfile", "-NonInteractive", "-Command", graphicsDriversScript},
				Findings: graphicsDriversFindings(),
			},
		},
		AllGood: "All good! No device reports a problem, and your graphics drivers " +
			"are less than a year old.",
		NotAllGood: "Something needs attention (see each check below). FMOS did not " +
			"change anything.",
	}
}

// problemDevicesScript lists each device Windows reports a problem with,
// with its problem code (the same code Device Manager shows) and what that
// code means, then ends with one "FMOS result:" line that
// problemDevicesFindings reads. The codes are numbers, so this works on
// every Windows language. Code 22 means someone turned the device off in
// Device Manager, which is usually on purpose. Code 45 means the device is
// not plugged in, so it is left out.
const problemDevicesScript = `$ErrorActionPreference = 'Stop'
$meanings = @{
  1 = 'its driver is not set up'; 3 = 'its driver may be damaged, or Windows is low on memory'
  10 = 'it cannot start'; 12 = 'it cannot get the resources it needs'
  14 = 'it needs a restart'; 18 = 'its driver needs to be reinstalled'
  19 = 'its settings are damaged'; 21 = 'Windows is removing it'
  22 = 'it is turned off in Device Manager'; 24 = 'it is missing or not working'
  28 = 'its driver is not installed'; 31 = 'its driver could not load'
  32 = 'its driver is turned off'; 37 = 'its driver failed to start'
  39 = 'its driver is missing or damaged'; 43 = 'Windows stopped it because it reported problems'
  48 = 'its driver is blocked because it is known to cause problems'
  52 = 'Windows cannot verify its driver''s signature'
}
$devices = @(Get-CimInstance Win32_PnPEntity | Where-Object { $_.ConfigManagerErrorCode -ne 0 -and $_.ConfigManagerErrorCode -ne 45 } | Sort-Object Name)
foreach ($d in $devices) {
  $name = $d.Name
  if (-not $name) { $name = $d.DeviceID }
  $code = [int]$d.ConfigManagerErrorCode
  $meaning = $meanings[$code]
  if (-not $meaning) { $meaning = 'see Device Manager for details' }
  '{0}: problem code {1}, {2}' -f $name, $code, $meaning
}
$problems = @($devices | Where-Object { $_.ConfigManagerErrorCode -ne 22 })
if ($problems.Count -gt 0) { 'FMOS result: devices with problems' }
elseif ($devices.Count -gt 0) { 'FMOS result: only turned-off devices' }
else { 'FMOS result: no device problems' }`

// problemDevicesFindings lists the "FMOS result:" lines problemDevicesScript
// prints, worst first.
func problemDevicesFindings() []Finding {
	return []Finding{
		{
			Phrase: "FMOS result: devices with problems",
			Meaning: "Windows reports a problem with the devices listed above. A " +
				"restart fixes some problems. For a missing or failing driver, try " +
				"\"Optional updates\", or the support page of the company that " +
				"made your PC or the device. FMOS did not change anything.",
		},
		{
			Phrase: "FMOS result: only turned-off devices",
			Meaning: "No device reports a problem. The devices listed above are " +
				"turned off in Device Manager, which is usually on purpose.",
			Good: true,
		},
		{
			Phrase:  "FMOS result: no device problems",
			Meaning: "No device reports a problem.",
			Good:    true,
		},
	}
}

// graphicsDriversScript lists each graphics card with its driver's version
// and date, then ends with one "FMOS result:" line that
// graphicsDriversFindings reads. For NVIDIA it also shows the short version
// NVIDIA's own app shows: 32.0.15.6094 is NVIDIA 560.94 (the last five
// digits of the last two parts).
const graphicsDriversScript = `$ErrorActionPreference = 'Stop'
$gpus = @(Get-CimInstance Win32_VideoController | Sort-Object Name)
$old = $false
$basic = $false
foreach ($g in $gpus) {
  $version = [string]$g.DriverVersion
  if ($g.Name -match 'NVIDIA' -and $version -match '(\d+)\.(\d+)$') {
    $digits = $Matches[1] + $Matches[2].PadLeft(4, '0')
    if ($digits.Length -ge 5) {
      $digits = $digits.Substring($digits.Length - 5)
      $version += ' (NVIDIA ' + $digits.Substring(0, 3) + '.' + $digits.Substring(3) + ')'
    }
  }
  $date = 'an unknown date'
  if ($g.DriverDate) {
    $date = $g.DriverDate.ToString('yyyy-MM-dd')
    if ($g.DriverDate -lt (Get-Date).AddYears(-1)) { $old = $true }
  }
  if ($g.Name -match 'Basic Display') { $basic = $true }
  '{0}: driver {1}, from {2}' -f $g.Name, $version, $date
}
if ($gpus.Count -eq 0) { 'FMOS result: no graphics found' }
elseif ($basic) { 'FMOS result: basic display driver' }
elseif ($old) { 'FMOS result: a graphics driver is over a year old' }
else { 'FMOS result: graphics drivers are recent' }`

// graphicsDriversFindings lists the "FMOS result:" lines
// graphicsDriversScript prints, worst first.
func graphicsDriversFindings() []Finding {
	return []Finding{
		{
			Phrase: "FMOS result: basic display driver",
			Meaning: "Windows is using its basic display driver, which usually means " +
				"your graphics card's own driver is missing. Choose \"Graphics card " +
				"app\" to get it from the card's maker.",
		},
		{
			Phrase:  "FMOS result: no graphics found",
			Meaning: "Windows did not list any graphics, so FMOS could not check their drivers.",
		},
		{
			Phrase: "FMOS result: a graphics driver is over a year old",
			Meaning: "A graphics driver above is more than a year old. A newer one " +
				"can fix crashes and help games run better. Choose \"Graphics card " +
				"app\" to get the latest from the card's maker.",
		},
		{
			Phrase:  "FMOS result: graphics drivers are recent",
			Meaning: "Your graphics drivers are less than a year old.",
			Good:    true,
		},
	}
}
