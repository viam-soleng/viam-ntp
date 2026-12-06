//go:build !linux

package viamntp

import "errors"

// setSystemTimezone is only implemented on Linux.
func setSystemTimezone(string) (bool, error) {
	return false, errors.New("timezone is only supported on Linux")
}
