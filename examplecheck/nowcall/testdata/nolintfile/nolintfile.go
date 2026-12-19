//nolint:examplecheck // whole-file suppression: a directive before the package clause

// Package nolintfile is suppressed as a whole, so nothing below is reported.
package nolintfile

import "time"

func Stamp() time.Time {
	return time.Now()
}
