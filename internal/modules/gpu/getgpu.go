package gpu

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "GPU"

func GetGPU() ([]collect.Field, error) {
	gpus, err := getGPUNames()
	if err != nil {
		return []collect.Field{}, fmt.Errorf("%s: %w", name, err)
	}
	var gpuFormat []collect.Field
	for _, gpu := range gpus {
		gpuFormat = append(gpuFormat, collect.Field{
			Name: name,
			Value: cleanGPUName(gpu),
		})
	}
	return gpuFormat, nil
}

func extractAllBrackets(s string) []string {
	var parts []string
	for {
		start := strings.IndexByte(s, '[')
		if start == -1 {
			break
		}
		end := strings.IndexByte(s[start+1:], ']')
		if end == -1 {
			break
		}
		parts = append(parts, s[start+1:start+1+end])
		s = s[start+1+end+1:]
	}
	return parts
}
// Clean GPU string
func cleanGPUName(line string) string {
	if idx := strings.LastIndex(line, "]: "); idx != -1 {
		line = line[idx+3:]
	} else if idx := strings.Index(line, "controller: "); idx != -1 {
		line = line[idx+len("controller: "):]
	}

	if revIdx := strings.LastIndex(line, " (rev "); revIdx != -1 {
		line = line[:revIdx]
	}

	brackets := extractAllBrackets(line)
	if len(brackets) >= 2 {
		return strings.TrimSpace(brackets[len(brackets)-1])
	}
	if len(brackets) == 1 {
		return strings.TrimSpace(brackets[0])
	}

	return strings.TrimSpace(line)
}

// Get GPU name from nvidia-smi or lspci
func getGPUNames() ([]string, error) {
	out, err := exec.Command("nvidia-smi", "--query-gpu=name", "--format=csv,noheader").Output()
	if err == nil {
		return parseLines(out), nil
	}
	out, err = exec.Command("lspci").Output()
	if err != nil {
		return nil, err
	}
	var gpus []string
	for _, line := range parseLines(out) {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "vga compatible controller") ||
			strings.Contains(lower, "3d controller") ||
			strings.Contains(lower, "display controller") {
			gpus = append(gpus, line)
		}
	}
	return gpus, nil
}

func parseLines(data []byte) []string {
	raw := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	var res []string
	for _, line := range raw {
		line = strings.TrimSpace(line)
		if line != "" {
			res = append(res, line)
		}
	}
	return res
}

