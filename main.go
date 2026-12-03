package main

import (
	"fmt"
	"sync"

	"github.com/D-O-O-T/btwfetch/internal/modules/cpu"
	"github.com/D-O-O-T/btwfetch/internal/modules/disks"
	"github.com/D-O-O-T/btwfetch/internal/modules/display"
	"github.com/D-O-O-T/btwfetch/internal/modules/host"
	"github.com/D-O-O-T/btwfetch/internal/modules/memory"
	"github.com/D-O-O-T/btwfetch/internal/modules/os"
	"github.com/D-O-O-T/btwfetch/internal/modules/shell"
	"github.com/D-O-O-T/btwfetch/internal/modules/source"
	"github.com/D-O-O-T/btwfetch/internal/modules/swap"
	"github.com/D-O-O-T/btwfetch/internal/modules/uptime"
)

func collectFields() []source.Fields {
	tasks := []func() source.Fields{
		os.GetOS,
		host.GetHost,
		uptime.GetUptime,
		shell.GetShell,
		display.GetDisplay,
		cpu.GetCPU,
		memory.GetMemory,
		swap.GetSwap,
	}

	results := make([]source.Fields, len(tasks))
	var wg sync.WaitGroup
	wg.Add(len(tasks))

	for i, task := range tasks {
		go func(i int, task func() source.Fields) {
			defer wg.Done()
			results[i] = task()
		}(i, task)
	}

	wg.Wait()
	results = append(results, disks.GetDisks()...)
	return results
}

func main() {
	fields := collectFields()

	for _, field := range fields {
		printField(field)
	}
}

func printField(f source.Fields) {
	fmt.Printf("%s: %s\n", f.Field, f.Value)
}
