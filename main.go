package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
	"github.com/D-O-O-T/btwfetch/internal/modules/cpu"
	"github.com/D-O-O-T/btwfetch/internal/modules/disks"
	"github.com/D-O-O-T/btwfetch/internal/modules/display"
	"github.com/D-O-O-T/btwfetch/internal/modules/gpu"
	"github.com/D-O-O-T/btwfetch/internal/modules/host"
	"github.com/D-O-O-T/btwfetch/internal/modules/memory"
	btwos "github.com/D-O-O-T/btwfetch/internal/modules/os"
	"github.com/D-O-O-T/btwfetch/internal/modules/shell"
	"github.com/D-O-O-T/btwfetch/internal/modules/swap"
	"github.com/D-O-O-T/btwfetch/internal/modules/uptime"
)

type ASCII struct {
	Path string `json:"path"`
}

type Collector struct {
	Active bool     `json:"active"`
	Colors []string `json:"colors"`
}

type Config struct {
	Collectors map[string]Collector `json:"collectors"`
	ASCII      ASCII                `json:"ascii"`
}

const (
	configPath = "$HOME/.config/btwfetch/config.json"
)

func loadConfig(path string) (Config, error) {
	const op = "main.loadConfig"
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", op, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("%s: %w", op, err)
	}
	return cfg, nil
}

type collector func() ([]collect.Field, error)

func singleCollector(fn func() (collect.Field, error)) collector {
	return func() ([]collect.Field, error) {
		f, err := fn()
		if err != nil {
			return nil, err
		}
		return []collect.Field{f}, nil
	}
}

func registryCollectors() map[string]collector {
	return map[string]collector{
		"os":      singleCollector(btwos.GetOS),
		"host":    singleCollector(host.GetHost),
		"uptime":  singleCollector(uptime.GetUptime),
		"shell":   singleCollector(shell.GetShell),
		"display": singleCollector(display.GetDisplay),
		"cpu":     singleCollector(cpu.GetCPU),
		"gpu":     gpu.GetGPU,
		"memory":  singleCollector(memory.GetMemory),
		"swap":    singleCollector(swap.GetSwap),
		"disks":   disks.GetDisks,
	}
}

func collectField(cfg Config) ([]collect.Field, error) {
	const op = "main.collector"

	reg := registryCollectors()

	order := []string{
		"os", "host", "uptime", "shell", "display",
		"cpu", "gpu", "memory", "swap", "disks",
	}
	var tasks []collector

	for _, name := range order {
		fn, exists := reg[name]
		if !exists {
			continue
		}
		if enabled, set := cfg.Collectors[name]; set && !enabled.Active {
			continue
		}
		tasks = append(tasks, fn)
	}

	var (
		wg      sync.WaitGroup
		errs    = make(chan error, len(tasks))
		batches = make([][]collect.Field, len(tasks))
	)

	for i, task := range tasks {
		wg.Add(1)
		go func(i int, t collector) {
			defer wg.Done()
			r, err := t()
			if err != nil {
				errs <- err
				return
			}
			batches[i] = r
		}(i, task)
	}

	wg.Wait()
	close(errs)

	var joined []error
	for err := range errs {
		joined = append(joined, fmt.Errorf("%s: %w", op, err))
	}

	var results []collect.Field
	for _, b := range batches {
		results = append(results, b...)
	}

	return results, errors.Join(joined...)
}

func main() {
	cfgPath := flag.String("config", configPath, "Path to config file")
	asciiImage := flag.String("ascii", "", "Path to ascii file")
	flag.Parse()

	cfg, err := loadConfig(*cfgPath)
	if err != nil {
		fmt.Println(err)
	}
	fields, err := collectField(cfg)
	if err != nil {
		fmt.Println(err)
	}

	if *asciiImage != "" {
		cfg.ASCII.Path = *asciiImage
	}

	if cfg.ASCII.Path == "" {
		cfg.ASCII.Path = "$HOME/.config/btwfetch/ascii/default"
		for _, f := range fields {
			if f.Name == "OS" {
				cfg.ASCII.Path = cfg.ASCII.Path + strings.ToLower(f.Value) + ".txt"
				break
			}
		}
	}

	asciiArt, _ := os.ReadFile(cfg.ASCII.Path)

	fmt.Print(block(asciiArt, printField(fields, cfg), 2))
}

func block(image []byte, info string, gap int) string {
	leftLines := strings.Split(strings.TrimRight(string(image), "\n"), "\n")
	rightLines := strings.Split(strings.TrimLeft(info, "\n"), "\n")

	maxLeftWidth := 0
	for _, line := range leftLines {
		if w := utf8.RuneCountInString(line); w > maxLeftWidth {
			maxLeftWidth = w
		}
	}

	totalRows := max(len(leftLines), len(rightLines))
	spacer := strings.Repeat(" ", gap)

	var out strings.Builder
	for i := 0; i < totalRows; i++ {
		var left string
		if i < len(leftLines) {
			left = leftLines[i]
		}

		var right string
		if i < len(rightLines) {
			right = rightLines[i]
		}

		pad := maxLeftWidth - utf8.RuneCountInString(left)
		if pad < 0 {
			pad = 0
		}

		out.WriteString(left)
		out.WriteString(strings.Repeat(" ", pad))
		out.WriteString(spacer)
		out.WriteString(right)
		out.WriteByte('\n')
	}

	return out.String()
}

func printField(lines []collect.Field, cfg Config) string {
	var s []string
	for _, line := range lines {
		for field, color := range cfg.Collectors {
			var r, g, b []any
			for _, c := range color.Colors {
				c = strings.TrimPrefix(c, "#")
				rgb, _ := strconv.ParseUint(c, 16, 32)

				r = append(r, (rgb>>16)&0xFF)
				g = append(g, (rgb>>8)&0xFF)
				b = append(b, rgb&0xFF)
			}
			if strings.EqualFold(line.Name, field) {
				s = append(s, fmt.Sprintf(
					"\033[38;2;%d;%d;%dm%s: \033[38;2;%d;%d;%dm%s\033[0m\n",
					r[0], g[0], b[0], line.Name,
					r[1], g[1], b[1], line.Value,
				))
				break
			}
		}
	}

	result := strings.Join(s, "")
	return result
}
