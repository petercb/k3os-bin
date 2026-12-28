//go:build !linux

package phase

import "time"

var processStart = time.Now()

// bootSeconds falls back to time since process start on platforms without
// CLOCK_BOOTTIME; tracing is only meaningful on Linux.
func bootSeconds() float64 {
	return time.Since(processStart).Seconds()
}
