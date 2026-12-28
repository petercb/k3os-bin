package phase

import "golang.org/x/sys/unix"

// bootSeconds returns seconds since boot (including time spent suspended),
// which is the same time base as the kernel's "[ 123.456]" log timestamps.
func bootSeconds() float64 {
	var ts unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_BOOTTIME, &ts); err != nil {
		return 0
	}
	return float64(ts.Sec) + float64(ts.Nsec)/1e9
}
