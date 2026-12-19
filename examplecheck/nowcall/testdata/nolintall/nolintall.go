// Package nolintall shows the directives that suppress every linter.
package nolintall

import "time"

func Suppressed() {
	_ = time.Now() //nolint:all
	_ = time.Now() //nolint
}
