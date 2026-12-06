package main

import ( "encoding/json" 
	"errors" 
	"fmt"
	"os"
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

type Config struct {
	Collectors map[string]bool `json:"collectors"`
	ASCII ASCII `json:"ascii"`
}

const (
	asciiPath = "/mnt/hdd/Dev/go/btwfetch/ascii/default/"
	configPath = "/mnt/hdd/Dev/go/btwfetch/config.json"
)

func loadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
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
		if enabled, set := cfg.Collectors[name]; set && !enabled {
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
		joined = append(joined, err)
	}

	var results []collect.Field
	for _, b := range batches {
		results = append(results, b...)
	}


	return results, errors.Join(joined...)
}

func main() {
	cfg, err := loadConfig("config.json") 
	if err != nil {
		fmt.Println(err)
	}
	fields, err := collectField(cfg)
	if err != nil {
		fmt.Println(err)
	}
	if cfg.ASCII.Path == "" {
		for _, f := range fields {
			if f.Name == "OS" {
				cfg.ASCII.Path = asciiPath + strings.ToLower(f.Value) + ".txt"
				break
			}
		}
	}

	asciiArt, _ := os.ReadFile(cfg.ASCII.Path)

	fmt.Print(block(string(asciiArt), printField(fields), 2))
}

func block(image, info string, gap int) string {
	leftLines := strings.Split(strings.TrimRight(image, "\n"), "\n")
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

func printField(lines []collect.Field) string {
	var s []string
	for _, line := range lines {
		s = append(s, fmt.Sprintf("%s: %s\n", line.Name, line.Value))
	}
	result := strings.Join(s, "")
	return result
}
