package kernel

import (
	"os/exec"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/modules/source"
)

const name = "Kernel"

func GetKernel() source.Fields {
	out, err := exec.Command("uname", "-r").Output()
	if err != nil {
		return source.Fields{Field: name}
	}
	return source.Fields{Field: name, Value: strings.TrimSpace(string(out))}
}
