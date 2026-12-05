package wm

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "WM"

var (
	reWMCheck = regexp.MustCompile(`window id # (0x[0-9a-f]+)`)
	reWMName  = regexp.MustCompile(`_NET_WM_NAME\(UTF8_STRING\) = "(.*)"`)
)

func GetWM() (collect.Field, error) {
	wmName, err := getWMName()
	if err != nil {
		return collect.Field{}, fmt.Errorf("%s: %w", name, err)
	}
	wm := getWMVersion(wmName)
	return collect.Field{Name: name, Value: wm}, nil
}

func getWMName() (string, error) {
	out, err := exec.Command("xprop", "-root", "_NET_SUPPORTING_WM_CHECK").Output()
	if err != nil {
		return "", err
	}
	m := reWMCheck.FindStringSubmatch(string(out))
	if len(m) < 2 {
		return "", fmt.Errorf("WM check window not found (Wayland?)")
	}
	wid := m[1]

	out, err = exec.Command("xprop", "-id", wid, "_NET_WM_NAME").Output()
	if err != nil {
		return "", err
	}
	m = reWMName.FindStringSubmatch(string(out))
	if len(m) < 2 {
		return "", fmt.Errorf("_NET_WM_NAME not found")
	}
	return m[1], nil
}

func getWMVersion(name string) string {
	lower := strings.ToLower(name)
	var cmd *exec.Cmd

	switch {
	case strings.Contains(lower, "kwin"):
		cmd = exec.Command("kwin_wayland", "--version")
	case strings.Contains(lower, "gnome") || strings.Contains(lower, "mutter"):
		cmd = exec.Command("gnome-shell", "--version")
	case strings.Contains(lower, "i3"):
		cmd = exec.Command("i3", "--version")
	case strings.Contains(lower, "sway"):
		cmd = exec.Command("sway", "--version")
	case strings.Contains(lower, "openbox"):
		cmd = exec.Command("openbox", "--version")
	case strings.Contains(lower, "xfwm") || strings.Contains(lower, "xfce"):
		cmd = exec.Command("xfwm4", "--version")
	case strings.Contains(lower, "fluxbox"):
		cmd = exec.Command("fluxbox", "-version")
	case strings.Contains(lower, "compiz"):
		cmd = exec.Command("compiz", "--version")
	default:
		return "unknown"
	}

	out, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
}
