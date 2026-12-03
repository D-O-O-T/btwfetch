package host

import (
	"os"

	"github.com/D-O-O-T/btwfetch/internal/modules/source"
)

const name = "Host"

func GetHost() source.Fields {
	host, err := os.Hostname()
	if err != nil {
		return source.Fields{Field: name}
	}
	return source.Fields{Field: name, Value: host}
}
