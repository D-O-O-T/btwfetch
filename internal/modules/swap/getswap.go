package swap

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "Swap"

const gib = 1024 * 1024 * 1024

func GetSwap() (collect.Field, error) {
	total, free, err := readSwapInfo()
	if err != nil {
		return collect.Field{}, fmt.Errorf("%s: %w", name, err)
	}

	used := total - free

	swap := fmt.Sprintf("%.2f GiB / %.2f GiB", float64(used)/gib, float64(total)/gib)
	return collect.Field{Name: name, Value: swap}, nil
}

func readSwapInfo() (total, free uint64, err error) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}

		key := strings.TrimSuffix(fields[0], ":")
		val, _ := strconv.ParseUint(fields[1], 10, 64) // kB

		switch key {
		case "SwapTotal":
			total = val * 1024
		case "SwapFree":
			free = val * 1024
		}
	}
	if err := sc.Err(); err != nil {
		return 0, 0, err
	}
	return total, free, sc.Err()
}
