package actions

// connectionOverviewEntry is the "Connection overview" menu entry: how the PC
// is connected, explained in plain English. It only reads. It has no
// Findings, because the overview itself is the result: the screen shows what
// the script prints, as it does for "Show network details".
func connectionOverviewEntry() Action {
	return Action{
		ID:      "connection-overview",
		Section: "network",
		Name:    "Connection overview",
		Description: "Shows how your PC is connected, in plain English: Wi-Fi or " +
			"cable, Wi-Fi signal, link speed, IP address, router, DNS, and whether " +
			"Windows can reach the internet. Changes nothing, and takes a few seconds.",
		Steps: []Step{{
			Name:    "Connection overview",
			Program: powerShell(),
			Label:   "PowerShell: Get-NetAdapter, Get-NetIPConfiguration, netsh wlan (a fixed, read-only script)",
			Args:    []string{"-NoProfile", "-NonInteractive", "-Command", connectionOverviewScript},
		}},
	}
}

// connectionOverviewScript describes each physical network adapter, then
// says what it all means. It reads numbers, not words, wherever it can
// (adapter state, adapter type, how Windows rates the connection), so it
// works on every Windows language. From "netsh wlan show interfaces" it only
// takes values that look the same in every language: the signal ("95%"),
// the band ("5 GHz"), the Wi-Fi type ("802.11ax"), and the "SSID" line. On
// recent Windows 11 versions, netsh shares these only when Location is on;
// without them, the script says so. Lines stay under 80 characters, because
// the output box cuts longer lines instead of wrapping them.
const connectionOverviewScript = `$ErrorActionPreference = 'Stop'
$knownDns = @{
  '1.1.1.1' = 'Cloudflare'; '1.0.0.1' = 'Cloudflare'
  '8.8.8.8' = 'Google'; '8.8.4.4' = 'Google'
  '9.9.9.9' = 'Quad9'; '149.112.112.112' = 'Quad9'
  '208.67.222.222' = 'OpenDNS'; '208.67.220.220' = 'OpenDNS'
}

function Format-Speed($bits) {
  if (-not $bits) { return 'unknown' }
  if ($bits -ge 1e9) { return '{0:0.#} Gbps' -f ($bits / 1e9) }
  return '{0:0} Mbps' -f ($bits / 1e6)
}

function Read-WifiDetails($adapter) {
  $details = @{}
  $netsh = Join-Path ([Environment]::SystemDirectory) 'netsh.exe'
  $guid = ([string]$adapter.InterfaceGuid).Trim('{}')
  try { $lines = @(& $netsh wlan show interfaces) } catch { return $details }
  $inside = $false
  foreach ($line in $lines) {
    $parts = ([string]$line) -split ':', 2
    if ($parts.Count -lt 2) { continue }
    $label = $parts[0].Trim()
    $value = $parts[1].Trim()
    if ($value -match '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$') {
      $inside = $value -eq $guid
      continue
    }
    if (-not $inside) { continue }
    if ($label -eq 'SSID') { $details['Network'] = $value }
    elseif ($value -match '^(\d{1,3})\s*%$') { $details['Signal'] = [int]$Matches[1] }
    elseif ($value -match '^(2[.,]4|5|6)\s*GHz$') { $details['Band'] = $Matches[1] -replace ',', '.' }
    elseif ($value -match '^802\.11([a-z]+)$') { $details['Radio'] = $Matches[1].ToLower() }
  }
  return $details
}

$adapters = @(Get-NetAdapter -Physical | Sort-Object InterfaceOperationalStatus, Name)
$connected = 0
$wifiUp = $false
$cableUp = $false
$signals = @()
$bands = @()
$wifiHidden = $false
$noAddress = $false
$internet = $false

if ($adapters.Count -eq 0) { 'Windows did not list any network adapters.' }
foreach ($a in $adapters) {
  $isWifi = $a.NdisPhysicalMedium -eq 9 -or $a.InterfaceType -eq 71
  $isCable = -not $isWifi -and ($a.NdisPhysicalMedium -eq 14 -or $a.InterfaceType -eq 6)
  $kind = 'Network adapter'
  if ($isWifi) { $kind = 'Wi-Fi' }
  elseif ($isCable) { $kind = 'Ethernet (network cable)' }
  elseif ($a.NdisPhysicalMedium -eq 8) { $kind = 'Mobile broadband' }
  $up = $a.InterfaceOperationalStatus -eq 1
  $off = [int]$a.AdminStatus -eq 2
  $state = 'Not connected'
  if ($off) { $state = 'Turned off' } elseif ($up) { $state = 'Connected' }

  if ($a -ne $adapters[0]) { '' }
  '[{0}] {1}' -f $state, $a.Name
  '  Type:         {0}' -f $kind
  '  Adapter:      {0}' -f $a.InterfaceDescription
  if ($off) {
    '  It is turned off in Windows. To turn it back on, open Settings >'
    '  Network & internet > Advanced network settings.'
    continue
  }
  if (-not $up) {
    if ($isWifi) { '  Not connected to a Wi-Fi network.' }
    elseif ($isCable) { '  No cable plugged in, or the device at the other end is off.' }
    continue
  }

  $connected++
  if ($isWifi) { $wifiUp = $true }
  if ($isCable) { $cableUp = $true }
  try {
    $config = Get-NetIPConfiguration -InterfaceIndex $a.ifIndex
  } catch {
    '  Windows did not give FMOS the addresses for this connection.'
    continue
  }
  $netProfile = @($config.NetProfile | Where-Object { $_ })[0]

  if ($isWifi) {
    $wifi = Read-WifiDetails $a
    $network = $wifi['Network']
    if (-not $network -and $netProfile) { $network = $netProfile.Name }
    if ($network) { '  Network:      {0}' -f $network }
    if ($wifi.ContainsKey('Signal')) {
      $signal = $wifi['Signal']
      $signals += $signal
      $word = 'weak'
      if ($signal -ge 80) { $word = 'excellent' }
      elseif ($signal -ge 60) { $word = 'good' }
      elseif ($signal -ge 40) { $word = 'fair' }
      '  Signal:       {0}% ({1})' -f $signal, $word
    } else {
      $wifiHidden = $true
      '  Signal:       Windows did not share it (see below)'
    }
    if ($wifi['Band']) {
      $bands += $wifi['Band']
      '  Band:         {0} GHz' -f $wifi['Band']
    }
    $radio = $wifi['Radio']
    if ($radio) {
      $generation = 'older Wi-Fi'
      if ($radio -eq 'be') { $generation = 'Wi-Fi 7' }
      elseif ($radio -eq 'ax' -and $wifi['Band'] -eq '6') { $generation = 'Wi-Fi 6E' }
      elseif ($radio -eq 'ax') { $generation = 'Wi-Fi 6' }
      elseif ($radio -eq 'ac') { $generation = 'Wi-Fi 5' }
      elseif ($radio -eq 'n') { $generation = 'Wi-Fi 4' }
      '  Wi-Fi type:   {0} (802.11{1})' -f $generation, $radio
    }
  }

  $receive = Format-Speed $a.ReceiveLinkSpeed
  $send = Format-Speed $a.TransmitLinkSpeed
  if ($receive -eq $send) { '  Link speed:   {0}' -f $receive }
  else { '  Link speed:   {0} receive, {1} send' -f $receive, $send }

  $addresses = @($config.IPv4Address | Where-Object { $_ })
  if ($addresses.Count -eq 0) {
    $noAddress = $true
    '  IP address:   none'
  }
  foreach ($ip in $addresses) {
    $how = ''
    if ($ip.IPAddress -like '169.254.*') {
      $noAddress = $true
      $how = ' (made up by Windows: your router did not answer)'
    }
    elseif ([int]$ip.PrefixOrigin -eq 3) { $how = ' (given by your router)' }
    elseif ([int]$ip.PrefixOrigin -eq 1) { $how = ' (set by hand)' }
    '  IP address:   {0}{1}' -f $ip.IPAddress, $how
  }

  $gateways = @($config.IPv4DefaultGateway | Where-Object { $_ } | ForEach-Object { $_.NextHop })
  if ($gateways.Count -eq 0) { '  Gateway:      none, so nothing past this network can be reached' }
  else { '  Gateway:      {0} (usually your router)' -f ($gateways -join ', ') }

  $dns = @($config.DNSServer | Where-Object { $_ -and $_.AddressFamily -eq 2 } | ForEach-Object { $_.ServerAddresses })
  $dnsNames = @(foreach ($d in $dns) {
    if ($gateways -contains $d) { '{0} (your router)' -f $d }
    elseif ($knownDns[$d]) { '{0} ({1})' -f $d, $knownDns[$d] }
    else { $d }
  })
  if ($dnsNames.Count -eq 0) { '  DNS servers:  none' }
  else { '  DNS servers:  {0}' -f ($dnsNames -join ', ') }

  $level = 0
  if ($netProfile) {
    $level = [math]::Max([int]$netProfile.IPv4Connectivity, [int]$netProfile.IPv6Connectivity)
  }
  if ($level -ge 4) {
    $internet = $true
    '  Internet:     yes, Windows checked that it reaches the internet'
  }
  elseif ($level -ge 2) { '  Internet:     no, Windows could only reach your local network' }
  else { '  Internet:     no, Windows sees no traffic on it' }
}

$physical = @($adapters | ForEach-Object { $_.ifIndex })
$others = @(Get-NetAdapter | Where-Object { $_.InterfaceOperationalStatus -eq 1 -and $physical -notcontains $_.ifIndex } | Sort-Object Name)
if ($others.Count -gt 0) {
  ''
  'Also on (virtual adapters, such as a VPN or a virtual machine network):'
  foreach ($o in $others) { '  {0} ({1})' -f $o.Name, $o.InterfaceDescription }
  '  A VPN sends your traffic through another server, which can add lag.'
}

''
'What this means:'
if ($connected -eq 0) {
  '  - Your PC is not connected to any network. Check that Wi-Fi is on and'
  '    Airplane mode is off, or that the network cable is plugged in.'
} elseif ($internet) {
  '  - Your PC is connected to the internet.'
} elseif ($noAddress) {
  '  - Your router did not give your PC an address, so it cannot reach the'
  '    internet. Restart your router (unplug it for 30 seconds), then your PC.'
} else {
  '  - Your PC is connected, but Windows could not reach the internet. Check'
  '    whether other devices are online. If they are not, restart your'
  '    router; if they are, restart your PC.'
}
if ($signals.Count -gt 0) {
  $weakest = ($signals | Measure-Object -Minimum).Minimum
  if ($weakest -lt 40) {
    '  - Your Wi-Fi signal is weak, which causes lag and dropped connections.'
    '    Move closer to the router, or use a network cable.'
  } elseif ($weakest -lt 60) {
    '  - Your Wi-Fi signal is only fair, which can cause lag. Moving closer'
    '    to the router, or using a network cable, usually helps.'
  }
}
if ($bands -contains '2.4') {
  '  - 2.4 GHz Wi-Fi reaches further, but it is slower and more crowded than'
  '    5 GHz. Near the router, 5 GHz is usually faster, if your router has it.'
}
if ($wifiHidden) {
  '  - Windows did not share the Wi-Fi details. On Windows 11, it shares'
  '    them only when Location is on: Settings > Privacy & security >'
  '    Location (turn on Location and "Let desktop apps access your location").'
}
if ($wifiUp -and $cableUp) {
  '  - Wi-Fi and a cable are both connected. Windows usually uses the cable.'
}
if ($connected -gt 0) {
  '  - Link speed is how fast your PC talks to your router, not your internet'
  '    speed. Your internet speed depends on your plan, and is usually lower.'
}`
