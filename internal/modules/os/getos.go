package os

import (
	"bufio"
	"os"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/modules/source"
)

const name = "OS"

func GetOS() source.Fields {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return source.Fields{Field: name}
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			v := strings.TrimPrefix(line, "PRETTY_NAME=")
			return source.Fields{Field: name, Value: strings.Trim(v, `"`)}

		}
	}
	return source.Fields{Field: name}
}
