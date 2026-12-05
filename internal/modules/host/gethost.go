package host

import (
	"fmt"
	"os"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "Host"

func GetHost() (collect.Field, error) {
	host, err := os.Hostname()
	if err != nil {
		return collect.Field{}, fmt.Errorf("%s: %w", name, err)
	}
	return collect.Field{Name: name, Value: host}, nil
}
