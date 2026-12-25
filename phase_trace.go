package main

import (
	"io"
	"os"
	"sync"
	"syscall"

	"github.com/petercb/k3os-bin/internal/iface"
	"github.com/petercb/k3os-bin/internal/phase"
)

// serialDevice is the console the QEMU integration tests capture to a file.
const serialDevice = "/dev/ttyS0"

var (
	serialMu   sync.Mutex
	serialFile *os.File
)

// setupPhaseTrace enables boot-phase markers for the QEMU integration tests.
// Tracing turns on when k3os.test_mode is on the kernel command line, when the
// harness set K3OS_PHASE_TRACE in init's environment (usable before /proc is
// mounted), or when an earlier process of this boot (before one of the init
// re-execs) already enabled it. Production boots never enable it and pay no cost.
func setupPhaseTrace(cl iface.CmdlineParser) {
	phase.Resume()
	if cl.Contains("k3os.test_mode") {
		phase.Enable()
	}
	phase.Attach(openSerial)
}

// openSerial opens the serial console once. It fails until /dev/ttyS0 exists,
// in which case the markers stay buffered and are written by a later marker or
// by phase.Flush.
func openSerial() (io.Writer, error) {
	serialMu.Lock()
	defer serialMu.Unlock()

	if serialFile != nil {
		return serialFile, nil
	}

	// O_NOCTTY: never make the serial line the controlling terminal of PID 1.
	f, err := os.OpenFile(serialDevice, os.O_WRONLY|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, err
	}
	serialFile = f
	return serialFile, nil
}
