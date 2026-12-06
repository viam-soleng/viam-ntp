package viamntp

import (
	"fmt"
	"time"

	// Embed the zone database so a timezone name validates the same way on
	// every host, whatever zoneinfo it has installed.
	_ "time/tzdata"
)

// setTimezone sets the host's timezone, reporting whether it changed anything.
// A variable so tests can stub it out.
var setTimezone = setSystemTimezone

// validateTimezone checks that name is an IANA zone name such as "UTC" or
// "America/New_York". time.LoadLocation also rejects ".." and absolute paths,
// so the name is safe to join onto the zoneinfo directory.
func validateTimezone(name string) error {
	if name == "Local" {
		return fmt.Errorf("timezone %q is not a zone name; use an IANA name such as \"UTC\"", name)
	}
	if _, err := time.LoadLocation(name); err != nil {
		return fmt.Errorf("unknown timezone %q: %w", name, err)
	}
	return nil
}

// applyTimezone sets the configured timezone, if any. Failure is logged and
// reported in status rather than failing the service, so the clock sync still
// runs on a machine where the timezone can't be changed.
func (s *viamNtpUpdate) applyTimezone() {
	if s.cfg.Timezone == "" {
		return
	}
	changed, err := setTimezone(s.cfg.Timezone)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.timezoneErr = err.Error()
		s.logger.Warnw("Failed to set the system timezone", "timezone", s.cfg.Timezone, "error", err)
		return
	}
	s.timezoneErr = ""
	if changed {
		// Running processes, viam-server and this module included, keep the zone
		// they started with until they restart.
		s.logger.Infow("Set the system timezone", "timezone", s.cfg.Timezone)
	}
}
