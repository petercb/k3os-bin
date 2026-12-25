package phase

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeEnv is an in-memory replacement for the process environment.
type fakeEnv map[string]string

func (e fakeEnv) get(k string) string   { return e[k] }
func (e fakeEnv) set(k, v string) error { e[k] = v; return nil }

// newTestTracer builds a Tracer with an injected environment and a clock that
// advances by one second per reading.
func newTestTracer(env fakeEnv) *Tracer {
	var tick float64
	return newTracer(env.get, env.set, func() float64 {
		tick++
		return tick
	})
}

func TestTracer_DisabledRecordsNothing(t *testing.T) {
	env := fakeEnv{}
	tr := newTestTracer(env)

	end := tr.Begin("bootstrap")
	end()
	tr.Mark("somewhere")

	assert.Empty(t, tr.Lines())
	assert.Empty(t, env[envLog], "disabled tracer must not touch the environment")
}

func TestTracer_BeginRecordsStartAndEnd(t *testing.T) {
	env := fakeEnv{}
	tr := newTestTracer(env)
	tr.Enable()

	end := tr.Begin("bootstrap.SetupEtc")
	end()

	assert.Equal(t, []string{
		"name=bootstrap.SetupEtc event=start uptime=1.000",
		"name=bootstrap.SetupEtc event=end uptime=2.000",
	}, tr.Lines())
}

func TestTracer_Mark(t *testing.T) {
	tr := newTestTracer(fakeEnv{})
	tr.Enable()

	tr.Mark("postchroot")

	assert.Equal(t, []string{"name=postchroot event=mark uptime=1.000"}, tr.Lines())
}

func TestTracer_PersistsAcrossProcesses(t *testing.T) {
	env := fakeEnv{}

	first := newTestTracer(env)
	first.Enable()
	first.Mark("prechroot")

	// A re-exec'd process shares only the environment.
	second := newTestTracer(env)
	second.Enable()
	second.Mark("postchroot")

	assert.Equal(t, []string{
		"name=prechroot event=mark uptime=1.000",
		"name=postchroot event=mark uptime=1.000",
	}, second.Lines())
}

func TestTracer_EnableIgnoresEmptyEnvEntries(t *testing.T) {
	tr := newTestTracer(fakeEnv{envLog: ";;name=a event=mark uptime=1.000;"})
	tr.Enable()

	assert.Equal(t, []string{"name=a event=mark uptime=1.000"}, tr.Lines())
}

func TestTracer_AttachFlushesBacklogThenStreams(t *testing.T) {
	tr := newTestTracer(fakeEnv{})
	tr.Enable()
	tr.Mark("early")

	var buf bytes.Buffer
	tr.Attach(func() (io.Writer, error) { return &buf, nil })
	assert.Equal(t, "K3OS_PHASE name=early event=mark uptime=1.000\n", buf.String())

	tr.Mark("late")
	assert.Equal(t,
		"K3OS_PHASE name=early event=mark uptime=1.000\n"+
			"K3OS_PHASE name=late event=mark uptime=2.000\n",
		buf.String())
}

func TestTracer_SinkUnavailableBuffersUntilFlush(t *testing.T) {
	tr := newTestTracer(fakeEnv{})
	tr.Enable()

	var buf bytes.Buffer
	available := false
	tr.Attach(func() (io.Writer, error) {
		if !available {
			return nil, errors.New("no /dev/ttyS0 yet")
		}
		return &buf, nil
	})

	tr.Mark("a")
	tr.Mark("b")
	assert.Empty(t, buf.String())

	available = true
	tr.Flush()

	assert.Equal(t,
		"K3OS_PHASE name=a event=mark uptime=1.000\n"+
			"K3OS_PHASE name=b event=mark uptime=2.000\n",
		buf.String())

	tr.Flush()
	assert.Equal(t, 2, bytes.Count(buf.Bytes(), []byte("\n")), "lines are written once")
}

func TestTracer_FlushWithoutSinkIsNoop(t *testing.T) {
	tr := newTestTracer(fakeEnv{})
	tr.Enable()
	tr.Mark("a")

	require.NotPanics(t, tr.Flush)
	assert.Len(t, tr.Lines(), 1)
}

func TestPackageLevelFunctionsAreNoopsWhenDisabled(t *testing.T) {
	require.NotPanics(t, func() {
		Begin("x")()
		Mark("y")
		Flush()
	})
}

func TestTracer_DisableResetsState(t *testing.T) {
	env := fakeEnv{}
	tr := newTestTracer(env)
	tr.Enable()
	tr.Mark("a")

	tr.Disable()
	tr.Mark("b")

	assert.Empty(t, tr.Lines())
	assert.Empty(t, env[envLog])
}

func TestTracer_ResumeEnabledByHarnessVariable(t *testing.T) {
	// The kernel passes dot-free "NAME=value" command line arguments to init
	// as environment variables, which works before /proc is mounted.
	env := fakeEnv{envTrigger: "1"}
	tr := newTestTracer(env)

	tr.Resume()
	tr.Mark("a")

	assert.Equal(t, []string{"name=a event=mark uptime=1.000"}, tr.Lines())
	assert.NotEmpty(t, env[envLog], "markers are persisted for the next re-exec")
}

func TestTracer_ResumeOnlyWhenPropagated(t *testing.T) {
	t.Run("nothing in environment stays disabled", func(t *testing.T) {
		env := fakeEnv{}
		tr := newTestTracer(env)

		tr.Resume()
		tr.Mark("a")

		assert.Empty(t, tr.Lines())
		assert.Empty(t, env[envLog])
	})

	t.Run("markers in environment enable tracing", func(t *testing.T) {
		env := fakeEnv{envLog: "name=a event=mark uptime=1.000"}
		tr := newTestTracer(env)

		tr.Resume()
		tr.Mark("b")

		assert.Equal(t, []string{
			"name=a event=mark uptime=1.000",
			"name=b event=mark uptime=1.000",
		}, tr.Lines())
	})
}

func TestTracer_NextProcessDoesNotRewriteFlushedLines(t *testing.T) {
	env := fakeEnv{}

	first := newTestTracer(env)
	first.Enable()
	var firstOut bytes.Buffer
	first.Attach(func() (io.Writer, error) { return &firstOut, nil })
	first.Mark("a")
	first.Mark("b")

	// The re-exec'd process inherits the history through the environment but
	// must only write what the previous process did not.
	second := newTestTracer(env)
	second.Enable()
	var secondOut bytes.Buffer
	second.Attach(func() (io.Writer, error) { return &secondOut, nil })
	second.Mark("c")

	assert.Equal(t, 2, bytes.Count(firstOut.Bytes(), []byte("\n")))
	assert.Equal(t, "K3OS_PHASE name=c event=mark uptime=1.000\n", secondOut.String())
}

func TestTracer_NextProcessWritesLinesThePreviousOneCouldNot(t *testing.T) {
	env := fakeEnv{}

	first := newTestTracer(env)
	first.Enable()
	first.Attach(func() (io.Writer, error) { return nil, errors.New("no /dev/ttyS0 yet") })
	first.Mark("early")

	second := newTestTracer(env)
	second.Enable()
	var out bytes.Buffer
	second.Attach(func() (io.Writer, error) { return &out, nil })

	assert.Equal(t, "K3OS_PHASE name=early event=mark uptime=1.000\n", out.String())
}
