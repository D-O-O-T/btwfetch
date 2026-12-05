package de

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "DE"

func GetDE() (collect.Field, error) {
	deName := detectDE()
	if deName == "" {
		return collect.Field{}, nil
	}

	v, err := deVersion(deName)
	if err != nil {
		return collect.Field{}, err
	}

	de := fmt.Sprintf("%s %s", deName, v)

	return collect.Field{Name: name, Value: de}, nil
}

func detectDE() string {
	for _, k := range []string{"XDG_CURRENT_DESKTOP", "DESKTOP_SESSION", "GDMSESSION"} {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

func deVersion(de string) (string, error) {
	de = strings.ToLower(de)
	var cmd *exec.Cmd

	switch {
	case strings.Contains(de, "gnome"):
		cmd = exec.Command("gnome-shell", "--version")
	case strings.Contains(de, "kde") || strings.Contains(de, "plasma"):
		cmd = exec.Command("plasmashell", "--version")
	case strings.Contains(de, "xfce"):
		cmd = exec.Command("xfce4-session", "--version")
	case strings.Contains(de, "cinnamon"):
		cmd = exec.Command("cinnamon", "--version")
	case strings.Contains(de, "mate"):
		cmd = exec.Command("mate-session", "--version")
	case strings.Contains(de, "lxqt"):
		cmd = exec.Command("lxqt-session", "--version")
	case strings.Contains(de, "lxde"):
		cmd = exec.Command("lxsession", "--version")
	default:
		return "", fmt.Errorf("unknown DE: %q", de)
	}

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("launch %q: %w", cmd.Path, err)
	}
	return strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0]), nil
}
