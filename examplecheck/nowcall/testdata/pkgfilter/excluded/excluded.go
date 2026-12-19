// Package excluded is outside the packages filter, so it is not checked.
package excluded

import "time"

func Stamp() time.Time {
	return time.Now()
}
