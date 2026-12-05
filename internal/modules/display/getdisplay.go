package display

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "Display"

var (
	// "HDMI-1 connected primary 1920x1080+0+0 (..."
	reConnected = regexp.MustCompile(`^(\S+) connected(?: primary)? (\d+)x(\d+)\+(-?\d+)\+(-?\d+)`)
	// "   1920x1080     60.00*+  50.00    59.94"
	reModeLine = regexp.MustCompile(`^\s+(\d+)x(\d+)\s+(.+)$`)
	// "60.00*", "60*", "59.94*"
	reRateTok = regexp.MustCompile(`([\d.]+)(\*?)`)
)

type Display struct {
	Name         string
	W, H, X, Y   int
	RefreshRates []string // все ставки с '*'
}

func GetDisplay() (collect.Field, error) {
	out, err := exec.Command("xrandr", "--current").Output()
	if err != nil {
		return collect.Field{}, fmt.Errorf("%s: %w", name, err)
	}

	var displays []Display
	var cur *Display

	for _, line := range strings.Split(string(out), "\n") {
		if m := reConnected.FindStringSubmatch(line); m != nil {
			w, _ := strconv.Atoi(m[2])
			h, _ := strconv.Atoi(m[3])
			x, _ := strconv.Atoi(m[4])
			y, _ := strconv.Atoi(m[5])
			displays = append(displays, Display{Name: m[1], W: w, H: h, X: x, Y: y})
			cur = &displays[len(displays)-1]
			continue
		}
		if cur == nil {
			continue
		}

		if m := reModeLine.FindStringSubmatch(line); m != nil {
			w, _ := strconv.Atoi(m[1])
			h, _ := strconv.Atoi(m[2])
			if w != cur.W || h != cur.H {
				continue
			}
			for _, tok := range reRateTok.FindAllStringSubmatch(m[3], -1) {
				if tok[2] == "*" {
					cur.RefreshRates = append(cur.RefreshRates, tok[1])
				}
			}
		}
	}
	var displayName, displayRefr string
	for _, d := range displays {
		displayName = fmt.Sprintf("%s %dx%d at (%d,%d)", d.Name, d.W, d.H, d.X, d.Y)
		if len(d.RefreshRates) == 0 {
			displayRefr = fmt.Sprintln("not reported by xrandr")
		} else {
			displayRefr = fmt.Sprintf("%s Hz", strings.Join(d.RefreshRates, " / "))
		}
	}
	display := fmt.Sprintf("%s, %s", displayName, displayRefr)
	return collect.Field{Name: name, Value: display}, nil
}
