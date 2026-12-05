package cpu

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "CPU"

func GetCPU() (collect.Field, error) {
	f, _ := os.Open("/proc/cpuinfo")
	defer f.Close()
	var cpu string
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		if strings.HasPrefix(line, "model name") {
			parts := strings.SplitN(line, ":", 2)
			cpu = fmt.Sprintf("%s", strings.TrimSpace(parts[1]))
			break
		}
	}
	return collect.Field{Name: name, Value: cpu}, nil
}
