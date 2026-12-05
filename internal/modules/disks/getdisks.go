package disks

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"
	"syscall"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "Disk"

type job struct {
	idx        int
	mountpoint string
	fstype     string
}

func GetDisks() ([]collect.Field, error) {
	f, err := os.Open("/proc/mounts")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var disks []collect.Field

	seen := map[string]bool{}
	sc := bufio.NewScanner(f)

	var jobs []job
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 {
			continue
		}
		device := unescape(fields[0])
		mountpoint := unescape(fields[1])
		fstype := fields[2]

		if skipFS[fstype] {
			continue
		}
		if isSkipMount(mountpoint) {
			continue
		}

		if seen[device] {
			continue
		}
		seen[device] = true

		jobs = append(jobs, job{idx: len(jobs), mountpoint: mountpoint, fstype: fstype})
	}

	results := make([]*collect.Field, len(jobs))
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup

	for _, j := range jobs {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			var st syscall.Statfs_t
			if err := syscall.Statfs(j.mountpoint, &st); err != nil {
				return
			}
			bsize := uint64(st.Bsize)
			total := st.Blocks * bsize
			free := st.Bavail * bsize
			used := total - free
			results[j.idx] = &collect.Field{
				Name: name,
				Value: fmt.Sprintf("%-15s %-8s %-10s / %-10s",
					j.mountpoint, j.fstype, human(used), human(total)),
			}
		}(j)
	}
	wg.Wait()

	for _, r := range results {
		if r != nil {
			disks = append(disks, *r)
		}
	}

	return disks, nil
}

var skipFS = map[string]bool{
	"proc": true, "sysfs": true, "devtmpfs": true, "devpts": true,
	"tmpfs": true, "ramfs": true, "cgroup": true, "cgroup2": true,
	"overlay": true, "squashfs": true, "nsfs": true, "mqueue": true,
	"debugfs": true, "tracefs": true, "securityfs": true, "pstore": true,
	"bpf": true, "autofs": true, "configfs": true, "fusectl": true,
	"binfmt_misc": true, "hugetlbfs": true,
}

var skipMounts = []string{
	"/proc", "/sys", "/dev", "/run",
	"/var/run", "/var/lock",
	"/var/lib/docker", "/var/lib/containers", "/var/lib/kubelet",
	"/snap", "/boot/efi",
}

func isSkipMount(mp string) bool {
	for _, p := range skipMounts {
		if mp == p || strings.HasPrefix(mp, p+"/") {
			return true
		}
	}
	return false
}

func unescape(s string) string {
	r := strings.NewReplacer(
		`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`,
	)
	return r.Replace(s)
}

func human(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}
