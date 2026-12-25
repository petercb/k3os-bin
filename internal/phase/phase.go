// Package phase records timestamped boot-phase markers for the QEMU
// integration tests.
//
// Tracing is off by default and every function is then a cheap no-op, so
// production boots are unaffected. When enabled (k3os.test_mode) each marker
// is kept in memory and mirrored into an environment variable, because the
// init binary re-execs itself several times (transferroot, enter-root, /init)
// and the environment is the only state that survives. Once a sink is attached
// the markers are written to it (the serial console in the tests) as
// "K3OS_PHASE name=<n> event=<start|end|mark> uptime=<seconds>" lines.
package phase

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
)

// envLog is the environment variable that carries markers across re-execs.
const envLog = "K3OS_PHASE_LOG"

// envTrigger enables tracing when set in init's environment. The QEMU harness
// adds "K3OS_PHASE_TRACE=1" to the kernel command line; the kernel hands
// dot-free NAME=value arguments to init as environment variables, so this works
// before /proc is mounted, unlike reading k3os.test_mode from /proc/cmdline.
const envTrigger = "K3OS_PHASE_TRACE"

// envFlushed carries how many of the logged lines have already been written to
// the sink, so a re-exec'd process does not write the inherited history again.
const envFlushed = "K3OS_PHASE_FLUSHED"

// linePrefix starts every line written to the sink.
const linePrefix = "K3OS_PHASE "

// Tracer records phase markers. The zero value is not usable; use newTracer.
type Tracer struct {
	mu      sync.Mutex
	enabled bool
	lines   []string
	flushed int
	sink    func() (io.Writer, error)

	now    func() float64
	getenv func(string) string
	setenv func(string, string) error
}

func newTracer(getenv func(string) string, setenv func(string, string) error, now func() float64) *Tracer {
	return &Tracer{getenv: getenv, setenv: setenv, now: now}
}

// Enable turns tracing on and loads any markers recorded by earlier processes
// in this boot from the environment.
func (t *Tracer) Enable() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.enabled = true
	t.lines = nil
	for _, l := range strings.Split(t.getenv(envLog), ";") {
		if l != "" {
			t.lines = append(t.lines, l)
		}
	}

	t.flushed = 0
	if n, err := strconv.Atoi(t.getenv(envFlushed)); err == nil && n > 0 {
		t.flushed = min(n, len(t.lines))
	}
}

// Disable turns tracing off and discards all recorded state.
func (t *Tracer) Disable() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.enabled = false
	t.lines = nil
	t.flushed = 0
	t.sink = nil
	_ = t.setenv(envLog, "")
	_ = t.setenv(envFlushed, "")
}

// Resume enables tracing if the harness asked for it (K3OS_PHASE_TRACE) or an
// earlier process of this boot left markers in the environment, i.e. only if
// tracing was enabled upstream. Otherwise it does nothing.
func (t *Tracer) Resume() {
	if t.getenv(envTrigger) != "" || t.getenv(envLog) != "" {
		t.Enable()
	}
}

// Begin records a start marker and returns a function that records the end.
func (t *Tracer) Begin(name string) func() {
	if !t.record(name, "start") {
		return func() {}
	}
	return func() { t.record(name, "end") }
}

// Mark records a single point-in-time marker.
func (t *Tracer) Mark(name string) {
	t.record(name, "mark")
}

// Attach sets where markers are written. The sink is called each time lines
// need writing; if it returns an error the lines are kept and retried on the
// next marker or Flush. Markers recorded so far are written immediately.
func (t *Tracer) Attach(sink func() (io.Writer, error)) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.sink = sink
	t.flushLocked()
}

// Flush retries writing any markers that have not reached the sink.
func (t *Tracer) Flush() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.flushLocked()
}

// Lines returns a copy of the recorded markers (without the line prefix).
func (t *Tracer) Lines() []string {
	t.mu.Lock()
	defer t.mu.Unlock()

	return append([]string(nil), t.lines...)
}

func (t *Tracer) record(name, event string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.enabled {
		return false
	}

	t.lines = append(t.lines, fmt.Sprintf("name=%s event=%s uptime=%.3f", name, event, t.now()))
	_ = t.setenv(envLog, strings.Join(t.lines, ";"))
	t.flushLocked()
	return true
}

func (t *Tracer) flushLocked() {
	if t.sink == nil || t.flushed >= len(t.lines) {
		return
	}

	w, err := t.sink()
	if err != nil {
		return
	}

	defer func() { _ = t.setenv(envFlushed, strconv.Itoa(t.flushed)) }()

	for t.flushed < len(t.lines) {
		if _, err := fmt.Fprintf(w, "%s%s\n", linePrefix, t.lines[t.flushed]); err != nil {
			return
		}
		t.flushed++
	}
}

var std = newTracer(os.Getenv, os.Setenv, bootSeconds)

// Enable turns on the process-wide tracer.
func Enable() { std.Enable() }

// Begin records a start marker on the process-wide tracer and returns the
// function that records the matching end marker.
func Begin(name string) func() { return std.Begin(name) }

// Mark records a point-in-time marker on the process-wide tracer.
func Mark(name string) { std.Mark(name) }

// Attach sets the sink of the process-wide tracer.
func Attach(sink func() (io.Writer, error)) { std.Attach(sink) }

// Flush retries writing pending markers of the process-wide tracer.
func Flush() { std.Flush() }

// Resume enables the process-wide tracer if an earlier process enabled it.
func Resume() { std.Resume() }

// Disable turns the process-wide tracer off and discards its state, including
// the environment variable. It exists so tests can use the global tracer.
func Disable() { std.Disable() }

// Lines returns the markers recorded by the process-wide tracer.
func Lines() []string { return std.Lines() }
