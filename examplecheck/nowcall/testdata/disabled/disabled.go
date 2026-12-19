// Package disabled would be reported, but the analyzer is turned off.
package disabled

import "time"

func Stamp() time.Time {
	return time.Now()
}
