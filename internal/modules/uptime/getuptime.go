package uptime

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/D-O-O-T/btwfetch/internal/modules/source"
)

const name = "Uptime"

func GetUptime() source.Fields {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return source.Fields{Field: name}
	}
	fields := strings.Fields(string(b))
	sec, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return source.Fields{Field: name}
	}
	d := time.Duration(sec * float64(time.Second))

	d = d.Round(time.Second)

	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	secs := int(d.Seconds()) % 60

	var uptime string

	switch {
	case days > 0:
		uptime = fmt.Sprintf("%dд %dч %dм", days, hours, mins)
	case hours > 0:
		uptime = fmt.Sprintf("%dч %dм %dс", hours, mins, secs)
	case mins > 0:
		uptime = fmt.Sprintf("%dм %dс", mins, secs)
	default:
		uptime = fmt.Sprintf("%dс", secs)
	}

	return source.Fields{Field: name, Value: uptime}
}
