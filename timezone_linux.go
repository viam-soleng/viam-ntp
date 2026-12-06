//go:build linux

package viamntp

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	zoneinfoDir   = "/usr/share/zoneinfo"
	localtimePath = "/etc/localtime"
	timezonePath  = "/etc/timezone"
)

// setSystemTimezone points /etc/localtime at the named zone. It uses
// timedatectl where systemd is running, so timedated sees the change, and
// otherwise (e.g. in a container) replaces the symlink itself. Needs root.
func setSystemTimezone(name string) (bool, error) {
	if current, err := currentTimezone(); err == nil && current == name {
		// Still repair a stale /etc/timezone, e.g. one left by an earlier build.
		writeTimezoneFile(name)
		return false, nil
	}

	zoneFile := filepath.Join(zoneinfoDir, name)
	if _, err := os.Stat(zoneFile); err != nil {
		return false, fmt.Errorf("timezone %q is not installed on this host: %w", name, err)
	}

	var tdErr error
	if path, err := exec.LookPath("timedatectl"); err == nil {
		out, err := exec.Command(path, "set-timezone", name).CombinedOutput()
		if err == nil {
			writeTimezoneFile(name)
			return true, nil
		}
		tdErr = fmt.Errorf("timedatectl set-timezone: %w: %s", err, strings.TrimSpace(string(out)))
	}

	if err := linkLocaltime(zoneFile); err != nil {
		if tdErr != nil {
			return false, fmt.Errorf("%w; fallback also failed: %w", tdErr, err)
		}
		return false, err
	}
	writeTimezoneFile(name)
	return true, nil
}

// writeTimezoneFile keeps /etc/timezone, which Debian-family tools read and
// timedatectl leaves alone, in step with /etc/localtime. It is fine for the
// file to be absent on other distros, so this never creates it.
func writeTimezoneFile(name string) {
	if _, err := os.Stat(timezonePath); err == nil {
		_ = os.WriteFile(timezonePath, []byte(name+"\n"), 0o644)
	}
}

// linkLocaltime atomically replaces /etc/localtime with a symlink to zoneFile.
func linkLocaltime(zoneFile string) error {
	tmp := localtimePath + ".viam-ntp.tmp"
	_ = os.Remove(tmp)
	if err := os.Symlink(zoneFile, tmp); err != nil {
		return fmt.Errorf("link %s (needs root): %w", localtimePath, err)
	}
	if err := os.Rename(tmp, localtimePath); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace %s (needs root): %w", localtimePath, err)
	}
	return nil
}

// currentTimezone reads the zone name from the /etc/localtime symlink.
func currentTimezone() (string, error) {
	target, err := os.Readlink(localtimePath)
	if err != nil {
		return "", err
	}
	_, name, ok := strings.Cut(target, "zoneinfo/")
	if !ok {
		return "", fmt.Errorf("%s points at %s, not a zoneinfo file", localtimePath, target)
	}
	return name, nil
}
