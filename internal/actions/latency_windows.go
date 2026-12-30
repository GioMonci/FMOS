package actions

// latencyCheckEntry is the "Speed and latency check" menu entry: it pings the
// router and a public server at the same moments, so the user can see which
// side is slow. It has no Findings, because the explanation at the end of the
// output is the result, as in the connection overview.
func latencyCheckEntry() Action {
	return Action{
		ID:      "latency-check",
		Section: "network",
		Group:   "Lag and speed",
		Name:    "Why am I lagging?",
		Description: "Pings your router and a public server on the internet (Cloudflare's " +
			"1.1.1.1, or Google's 8.8.8.8 if that does not answer) 20 times each, then " +
			"explains whether lag comes from your own Wi-Fi or cable, or from past your " +
			"router. A ping is a tiny \"are you there?\" message. Changes nothing, and " +
			"takes about 10 seconds, or up to a minute on a bad connection.",
		Steps: []Step{{
			Name:    "Router and internet pings",
			Program: powerShell(),
			Label:   "PowerShell: ping your router and 1.1.1.1 or 8.8.8.8 (a fixed, read-only script)",
			Args:    []string{"-NoProfile", "-NonInteractive", "-Command", latencyScript},
			Explain: explainLatency,
		}},
	}
}

// speedTestEntry is the "Internet speed test" menu entry. Windows has no
// speed test of its own, so it opens a website. FMOS runs nothing itself.
func speedTestEntry() Action {
	return Action{
		ID:      "speed-test",
		Section: "network",
		Group:   "Lag and speed",
		Name:    "Internet speed test",
		Description: "Opens fast.com, Netflix's free speed test, in your browser. It starts " +
			"by itself and shows your download speed. It downloads a lot of data, so " +
			"avoid it on a connection with a data limit, such as a phone hotspot. FMOS " +
			"does not run anything itself.",
		Link: "https://fast.com/",
		Opened: "Opened fast.com in your browser. The big number is your download speed; " +
			"\"Show more info\" adds upload speed and latency. Compare it with the speed " +
			"your internet plan promises. If it is much lower on Wi-Fi, try again close " +
			"to the router or with a network cable.",
		NeedsInternet: true,
	}
}

// latencyScript finds the connection Windows uses for the internet (the
// default route with the lowest metric), then pings its router and a public
// server in turn, so both see the same moment. It only prints facts;
// explainLatency reads these exact lines, so change both together. It uses
// .NET's Ping instead of ping.exe, whose output changes with the Windows
// language. One ping to each first is not counted: it wakes up Wi-Fi and
// finds a server that answers. A VPN's route can have no router address
// (0.0.0.0), and then only the internet is pinged.
const latencyScript = `$ErrorActionPreference = 'Stop'
$ping = New-Object System.Net.NetworkInformation.Ping
function Send-Ping([string]$address) {
  try {
    $reply = $ping.Send($address, 1000)
    if ([int]$reply.Status -eq 0) { return [int]$reply.RoundtripTime }
  } catch { }
  return -1
}
function Format-Ping([int]$ms) {
  if ($ms -lt 0) { return 'no reply' }
  return '{0,5} ms' -f $ms
}

$route = $null
$adapter = $null
$routes = @(Get-NetRoute -DestinationPrefix '0.0.0.0/0' -ErrorAction SilentlyContinue |
  Sort-Object { [int]$_.RouteMetric + [int]$_.InterfaceMetric })
foreach ($r in $routes) {
  $a = @(Get-NetAdapter -InterfaceIndex $r.ifIndex -ErrorAction SilentlyContinue)[0]
  if ($a -and $a.InterfaceOperationalStatus -ne 1) { continue }
  $route = $r
  $adapter = $a
  break
}

if (-not $route) {
  'Connection: none'
} else {
  $kind = 'virtual adapter'
  if ($adapter -and $adapter.HardwareInterface) {
    $kind = 'other'
    if ($adapter.NdisPhysicalMedium -eq 9 -or $adapter.InterfaceType -eq 71) { $kind = 'Wi-Fi' }
    elseif ($adapter.NdisPhysicalMedium -eq 14 -or $adapter.InterfaceType -eq 6) { $kind = 'network cable' }
  }
  $router = [string]$route.NextHop
  if ($router -eq '0.0.0.0') { $router = '' }

  $online = 'no'
  foreach ($p in @(Get-NetConnectionProfile -ErrorAction SilentlyContinue)) {
    if ([int]$p.IPv4Connectivity -ge 4 -or [int]$p.IPv6Connectivity -ge 4) { $online = 'yes' }
  }

  'Connection: {0}' -f $kind
  if ($router) { 'Router: {0}' -f $router } else { 'Router: none' }
  'Windows says online: {0}' -f $online

  $server = '1.1.1.1'
  foreach ($candidate in '1.1.1.1', '8.8.8.8') {
    if ((Send-Ping $candidate) -ge 0) { $server = $candidate; break }
  }
  if ($router) { $null = Send-Ping $router }
  'Internet server: {0}' -f $server
  ''
  foreach ($i in 1..20) {
    $text = 'Ping {0,2} of 20:' -f $i
    if ($router) { $text += '   router {0}' -f (Format-Ping (Send-Ping $router)) }
    $text += '   internet {0}' -f (Format-Ping (Send-Ping $server))
    $text
    Start-Sleep -Milliseconds 250
  }
}`
