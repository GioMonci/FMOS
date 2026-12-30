package actions

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// What counts as slow. The speed and latency check sends 20 pings each way,
// so a single lost one is 5% and can be chance.
const (
	slowRouterMS   = 30  // average to the router; a healthy home network is under 10
	okInternetMS   = 50  // average to the internet that nobody notices
	slowInternetMS = 100 // average to the internet that causes noticeable lag
	lostPings      = 2   // this many lost pings is a problem
	jumpMS         = 50  // a ping this much slower than the average is a jump
	jumpyPings     = 3   // this many jumps is a problem
)

// pings is how one side of the connection answered.
type pings struct {
	times []int // milliseconds, for each ping that was answered
	lost  int
}

func (p pings) sent() int { return len(p.times) + p.lost }

func (p pings) answered() bool { return len(p.times) > 0 }

func (p pings) average() int {
	if !p.answered() {
		return 0
	}
	total := 0
	for _, ms := range p.times {
		total += ms
	}
	return (total + len(p.times)/2) / len(p.times)
}

func (p pings) worst() int {
	worst := 0
	for _, ms := range p.times {
		worst = max(worst, ms)
	}
	return worst
}

// unsteady reports whether pings got lost or their times jumped around,
// which feels like stutter even when the average is fine.
func (p pings) unsteady() bool {
	jumps := 0
	for _, ms := range p.times {
		if ms >= p.average()+jumpMS {
			jumps++
		}
	}
	return p.lost >= lostPings || jumps >= jumpyPings
}

// summary is one line, such as "average 12 ms, slowest 40 ms, lost 0 of 20".
func (p pings) summary() string {
	if !p.answered() {
		return fmt.Sprintf("no answer to any of %d pings", p.sent())
	}
	return fmt.Sprintf("average %s, slowest %s, lost %d of %d",
		milliseconds(p.average()), milliseconds(p.worst()), p.lost, p.sent())
}

func milliseconds(ms int) string {
	if ms == 0 {
		return "under 1 ms"
	}
	return fmt.Sprintf("%d ms", ms)
}

// latency is everything the check's script printed.
type latency struct {
	connection string // "Wi-Fi", "network cable", "virtual adapter", "other", or "none"
	hasRouter  bool   // Windows knows the router's address, so it was pinged
	online     bool   // Windows itself says it can reach the internet
	router     pings
	internet   pings
}

var (
	latencyFact = regexp.MustCompile(`^(Connection|Router|Windows says online):\s+(.+)$`)
	latencyPing = regexp.MustCompile(`(router|internet)\s+(?:(\d+) ms|no reply)`)
)

// readLatency reads the lines latencyScript prints. FMOS writes those lines
// itself, so they are the same in every Windows language.
func readLatency(output []string) latency {
	var found latency
	for _, line := range output {
		if fact := latencyFact.FindStringSubmatch(line); fact != nil {
			switch fact[1] {
			case "Connection":
				found.connection = fact[2]
			case "Router":
				found.hasRouter = fact[2] != "none"
			case "Windows says online":
				found.online = fact[2] == "yes"
			}
			continue
		}
		if !strings.HasPrefix(line, "Ping ") {
			continue
		}
		for _, ping := range latencyPing.FindAllStringSubmatch(line, -1) {
			side := &found.router
			if ping[1] == "internet" {
				side = &found.internet
			}
			ms, err := strconv.Atoi(ping[2])
			if err != nil { // "no reply" has no number
				side.lost++
				continue
			}
			side.times = append(side.times, ms)
		}
	}
	return found
}

// explainLatency turns the pings into averages and says what they point to.
// Lines stay under 80 characters, because the output box cuts longer lines
// instead of wrapping them.
func explainLatency(output []string) []string {
	found := readLatency(output)
	if found.connection == "none" {
		return []string{
			"",
			"What this means:",
			"  - Your PC is not connected to a network that leads to the internet.",
			"    Check that Wi-Fi is on and Airplane mode is off, or that the network",
			"    cable is plugged in. \"Connection overview\" shows more.",
		}
	}
	if found.internet.sent() == 0 {
		return []string{"", "FMOS could not read any ping results, so it cannot say how fast your", "connection answers."}
	}

	lines := []string{"", "Results:"}
	if found.hasRouter {
		lines = append(lines, "  Your router:   "+found.router.summary())
	}
	lines = append(lines, "  The internet:  "+found.internet.summary(), "", "What this means:")
	lines = append(lines, found.verdict()...)
	if found.connection == "virtual adapter" {
		lines = append(lines,
			"  - Your traffic goes through a virtual adapter, such as a VPN, which can",
			"    add lag. If you use a VPN, turn it off and run this again to compare.")
	}
	if !found.internet.answered() {
		return lines // the tips below are about a connection that works
	}
	return append(lines,
		"  - This measures how quickly your connection answers, not how much it can",
		"    download. For that, choose \"Internet speed test\" in this menu.",
		"  - Lag comes and goes, so run this again while you are lagging.")
}

// verdict says where the problem is, if there is one. The internet result
// decides whether there is a problem at all: many routers answer pings
// slowly, or never, while passing traffic on just fine.
func (l latency) verdict() []string {
	routerBad := l.router.answered() && (l.router.average() > slowRouterMS || l.router.unsteady())

	if !l.internet.answered() {
		switch {
		case l.online:
			return []string{
				"  - Nothing on the internet answered, but Windows says you are online. This",
				"    network probably blocks pings, as many work and school networks do, so",
				"    this check cannot measure it.",
			}
		case l.router.answered():
			return []string{
				"  - Your router answers, but the internet does not. The problem is probably",
				"    past your PC: your modem, or your internet provider. Restart your modem",
				"    and router (unplug them for 30 seconds). If that does not help, contact",
				"    your provider.",
			}
		default:
			return []string{
				"  - Neither your router nor the internet answered. Restart your router",
				"    (unplug it for 30 seconds), then your PC, and run this again.",
			}
		}
	}

	average := l.internet.average()
	switch {
	case average <= okInternetMS && !l.internet.unsteady():
		return []string{
			"  - All good! Your connection answers quickly and steadily, which is fine for",
			"    games and video calls. If something still lags, it is probably that app",
			"    or website, or your PC being busy.",
		}
	case routerBad:
		return append([]string{
			"  - The slowdown starts between your PC and your router, not at your internet",
			"    provider.",
		}, l.localAdvice()...)
	case average <= slowInternetMS && !l.internet.unsteady():
		return []string{
			"  - Your connection is steady and fine for most things. Fast online games may",
			"    feel slightly slow.",
		}
	}

	problem := "is slow to answer"
	if l.internet.unsteady() {
		problem = "is not steady"
	}
	if !l.router.answered() {
		return []string{
			"  - Your connection " + problem + ", which causes lag. Your router did not",
			"    answer pings (many never do), so FMOS cannot tell whether the cause is",
			"    your own network or your provider. Try a network cable, or move closer",
			"    to the router, and run this again.",
		}
	}
	return []string{
		"  - Your connection " + problem + ", which causes lag. Your router answers",
		"    well, so the cause is probably past it: something at home using a lot of",
		"    internet (downloads, streaming, backups), or your internet provider.",
		"    Pause those and run this again. If it stays like this, contact your",
		"    provider.",
	}
}

// localAdvice is what to try when the slow part is the user's own network.
func (l latency) localAdvice() []string {
	switch l.connection {
	case "Wi-Fi":
		return []string{
			"  - You are on Wi-Fi. Move closer to the router, use its 5 GHz network if it",
			"    has one, or use a network cable. Restarting the router can help too.",
		}
	case "network cable":
		return []string{
			"  - You are on a network cable. Try another cable or another port on the",
			"    router, and restart the router (unplug it for 30 seconds).",
		}
	default:
		return []string{
			"  - Restart your router (unplug it for 30 seconds), and run this again.",
		}
	}
}
