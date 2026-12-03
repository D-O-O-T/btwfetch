package shell

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/modules/source"
)

const name = "Shell"

func GetShell() source.Fields {
	shellName, shellVersion, err := getShellInfo()
	if err != nil {
		return source.Fields{Field: name}
	}
	shell := fmt.Sprintf("%s %s", shellName, shellVersion)
	return source.Fields{Field: name, Value: shell}
}

func getShellInfo() (name, version string, err error) {
	shellPath := os.Getenv("SHELL")
	if shellPath == "" {
		return "", "", fmt.Errorf("не удалось определить путь к оболочке: %w", err)
	}

	name = filepath.Base(shellPath)

	switch name {
	case "bash":
		version = os.Getenv("BASH_VERSION")
		if version == "" {
			out, err := exec.Command(shellPath, "--version").Output()
			if err == nil {
				fields := strings.Fields(string(out))
				for i, f := range fields {
					if f == "version" && i+1 < len(fields) {
						version = strings.TrimSuffix(fields[i+1], "(1)-release")
						break
					}
				}
			}
		}
	case "zsh":
		version = runVersionCommand(shellPath, 1)
	case "fish":
		version = runVersionCommand(shellPath, 2)
	case "nu":
		version = runVersionCommand(shellPath, 0)
	default:
		version = "unknown"
	}

	return name, version, nil
}

func runVersionCommand(shellPath string, fieldIndex int) string {
	out, err := exec.Command(shellPath, "--version").Output()
	if err != nil {
		return "unknown"
	}
	fields := strings.Fields(string(out))
	if fieldIndex < len(fields) {
		return fields[fieldIndex]
	}
	return "unknown"
}
