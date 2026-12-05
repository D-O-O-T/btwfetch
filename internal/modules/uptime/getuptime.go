package uptime

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "Uptime"

func GetUptime() (collect.Field, error) {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return collect.Field{}, fmt.Errorf("%s: %w", name, err)
	}
	line := strings.Fields(string(b))
	sec, err := strconv.ParseFloat(line[0], 64)
	if err != nil {
		return collect.Field{}, fmt.Errorf("%s: %w", name, err)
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

	return collect.Field{Name: name, Value: uptime}, nil
}
