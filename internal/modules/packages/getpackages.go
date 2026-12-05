package packages

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/D-O-O-T/btwfetch/internal/domain/collect"
)

const name = "Packages"

func GetPackages() (collect.Field, error) {
	pkgs, mng, err := listPackages()
	if err != nil {
		return collect.Field{}, fmt.Errorf("%s: %w", name, err)
	}
	fk, err := countFlatpak()
	if err != nil {
		return collect.Field{}, fmt.Errorf("%s: %w", name, err)
	}
	var pkg string
	pkg = fmt.Sprintf("%d (%s)", len(pkgs), mng)

	if fk != 0 {
		pkg = fmt.Sprintf("%d (%s) %d (flatpaks)", len(pkgs), mng, fk)
	}

	return collect.Field{Name: name, Value: pkg}, nil
}

func detectPackageManager() (name string, args []string, err error) {
	// Debian/Ubuntu
	if exists("/var/lib/dpkg/status") {
		return "dpkg-query", []string{"-W", "-f=${Package} ${Version}\n"}, nil
	}
	// RHEL/Fedora/CentOS
	if exists("/var/lib/rpm") || exists("/usr/lib/sysimage/rpm") {
		return "rpm", []string{"-qa", "--qf", "%{NAME} %{VERSION}-%{RELEASE}\n"}, nil
	}
	// Arch
	if exists("/var/lib/pacman/local") {
		return "pacman", []string{"-Q"}, nil
	}
	// Alpine
	if exists("/lib/apk/db/installed") {
		return "apk", []string{"info", "-v"}, nil
	}
	// openSUSE
	if exists("/usr/bin/zypper") {
		return "zypper", []string{"--quiet", "se", "-i", "-s"}, nil
	}
	// Gentoo
	if exists("/var/db/pkg") {
		return "qlist", []string{"-Iv"}, nil
	}
	return "", nil, fmt.Errorf("Unknown package manager")
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func listPackages() ([]string, string, error) {
	name, args, err := detectPackageManager()
	if err != nil {
		return nil, "", err
	}
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", name, err)
	}
	var pkgs []string
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" {
			pkgs = append(pkgs, line)
		}
	}
	return pkgs, name, sc.Err()
}

func countFlatpak(args ...string) (int, error) {
	cmdArgs := append([]string{"list"}, args...)
	out, err := exec.Command("flatpak", cmdArgs...).Output()
	if err != nil {
		return 0, err
	}

	text := strings.TrimSpace(string(out))
	if text == "" {
		return 0, nil
	}

	lines := strings.Split(text, "\n")
	count := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count, nil
}
