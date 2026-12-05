package os

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "OS"

func GetOS() (collect.Field, error) {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return collect.Field{}, fmt.Errorf("%s: %w", name, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			v := strings.TrimPrefix(line, "PRETTY_NAME=")
			return collect.Field{Name: name, Value: strings.Trim(v, `"`)}, nil

		}
	}
	return collect.Field{Name: name, Value: "unknown"}, nil
}
