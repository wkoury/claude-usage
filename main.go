package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Gruvbox Dark palette — ANSI true-color
const (
	reset    = "\033[0m"
	fg0      = "\033[38;2;251;241;199m" // #fbf1c7
	bgOrange = "\033[48;2;214;93;14m"   // #d65d0e
	bgYellow = "\033[48;2;215;153;33m"  // #d79921
	bgAqua   = "\033[48;2;104;157;106m" // #689d6a
	bgBlue   = "\033[48;2;69;133;136m"  // #458588
	bgBg1    = "\033[48;2;60;56;54m"    // #3c3836
	bgPurple = "\033[48;2;177;98;134m"  // #b16286
	bgRed    = "\033[48;2;204;36;29m"   // #cc241d
	fgOrange = "\033[38;2;214;93;14m"
	fgYellow = "\033[38;2;215;153;33m"
	fgAqua   = "\033[38;2;104;157;106m"
	fgBlue   = "\033[38;2;69;133;136m"
	fgBg1    = "\033[38;2;60;56;54m"
	fgPurple = "\033[38;2;177;98;134m"
	fgRed    = "\033[38;2;204;36;29m"

	// Powerline right-arrow separator (requires Nerd/Powerline font)
	arrow = "\ue0b0"

	barWidth = 20
)

const (
	cacheFile   = "/tmp/.claude_usage_cache"
	fetchScript = "/Users/koury/.claude/fetch-anthropic-limits.sh"
)

type usageData struct {
	pct5h    int
	pct7d    int
	reset5h  time.Time
	reset7d  time.Time
	hasReset bool
}

func readCache() (*usageData, error) {
	f, err := os.Open(cacheFile)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if len(lines) < 2 {
		return nil, fmt.Errorf("insufficient cache data")
	}

	pct5h, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil {
		return nil, err
	}
	pct7d, err := strconv.Atoi(strings.TrimSpace(lines[1]))
	if err != nil {
		return nil, err
	}

	d := &usageData{pct5h: pct5h, pct7d: pct7d}
	if len(lines) >= 4 {
		t5h, e1 := time.Parse(time.RFC3339Nano, strings.TrimSpace(lines[2]))
		t7d, e2 := time.Parse(time.RFC3339Nano, strings.TrimSpace(lines[3]))
		if e1 == nil && e2 == nil {
			d.reset5h = t5h
			d.reset7d = t7d
			d.hasReset = true
		}
	}
	return d, nil
}

func isFresh(maxAge time.Duration) bool {
	fi, err := os.Stat(cacheFile)
	if err != nil {
		return false
	}
	return time.Since(fi.ModTime()) < maxAge
}

// utilColors returns the bg/fg color pair for a given utilization %.
func utilColors(pct int) (bg, fg string) {
	switch {
	case pct >= 90:
		return bgRed, fgRed
	case pct >= 70:
		return bgOrange, fgOrange
	case pct >= 40:
		return bgYellow, fgYellow
	default:
		return bgAqua, fgAqua
	}
}

// bar builds a progress bar string using filled/empty block chars.
// The entire bar lives on one background (set by the caller); only the
// foreground characters differ — ▓ for filled, ░ for empty.
func bar(pct, width int) string {
	filled := min(int(math.Round(float64(pct)/100.0*float64(width))), width)
	return strings.Repeat("▓", filled) + strings.Repeat("░", width-filled)
}

// formatCountdown always returns a fixed 7-char string so both rows align.
func formatCountdown(t time.Time) string {
	d := time.Until(t)
	if d <= 0 {
		return "    now"
	}
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%2dd %2dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%2dh %2dm", hours, mins)
	}
	return fmt.Sprintf("    %2dm", mins)
}

// printRow renders one usage row in powerline style:
//
//	[purple: label][arrow][util: bar + pct][arrow][bg1: countdown][arrow]
func printRow(label string, pct int, resetAt time.Time, hasReset bool) {
	bgUtil, fgUtil := utilColors(pct)

	// Label segment
	fmt.Printf("%s%s %s %s", fg0, bgPurple, label, reset)
	// purple → util transition
	fmt.Printf("%s%s%s%s", fgPurple, bgUtil, arrow, reset)
	// Util segment: bar + percentage (all on bgUtil)
	fmt.Printf("%s%s %s %3d%% %s", fg0, bgUtil, bar(pct, barWidth), pct, reset)
	// util → bg1 transition
	fmt.Printf("%s%s%s%s", fgUtil, bgBg1, arrow, reset)
	// Countdown segment
	if hasReset {
		fmt.Printf("%s%s  resets in %s  %s", fg0, bgBg1, formatCountdown(resetAt), reset)
	} else {
		fmt.Printf("%s%s                  %s", fg0, bgBg1, reset)
	}
	// Trailing arrow
	fmt.Printf("%s%s%s\n", fgBg1, arrow, reset)
}

func main() {
	// Refresh if missing or stale (> 5 min), or if a reset has already passed.
	needRefresh := !isFresh(5 * time.Minute)
	if !needRefresh {
		if d, err := readCache(); err == nil && d.hasReset {
			if time.Now().After(d.reset5h) || time.Now().After(d.reset7d) {
				needRefresh = true
			}
		}
	}
	if needRefresh {
		if err := exec.Command("bash", fetchScript).Run(); err != nil {
			fmt.Fprintf(os.Stderr, "warning: fetch failed: %v\n", err)
		}
	}

	d, err := readCache()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Header
	fmt.Printf("%s%s  Claude Usage %s%s%s%s\n",
		fg0, bgBlue, reset, fgBlue, arrow+reset, reset)

	printRow("5h", d.pct5h, d.reset5h, d.hasReset)
	printRow("7d", d.pct7d, d.reset7d, d.hasReset)
}
