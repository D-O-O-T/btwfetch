package kernel

import (
	"os/exec"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "Kernel"

func GetKernel() (collect.Field, error) {
	out, err := exec.Command("uname", "-r").Output()
	if err != nil {
		return collect.Field{}, err
	}
	return collect.Field{Name: name, Value: strings.TrimSpace(string(out))}, nil
}
