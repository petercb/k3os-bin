package main

import (
	"testing"

	"github.com/petercb/k3os-bin/internal/cmdline"
	"github.com/petercb/k3os-bin/internal/phase"
	"github.com/stretchr/testify/assert"
)

// Not parallel: uses the process-wide phase tracer.
func TestSetupPhaseTrace(t *testing.T) {
	tests := []struct {
		name       string
		cmdline    string
		wantMarker bool
	}{
		{name: "test mode enables tracing", cmdline: "console=ttyS0 k3os.test_mode", wantMarker: true},
		{name: "production boot stays silent", cmdline: "console=ttyS0 k3os.debug", wantMarker: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(phase.Disable)

			setupPhaseTrace(cmdline.NewFromString(tc.cmdline))
			phase.Mark("probe")

			if tc.wantMarker {
				assert.Len(t, phase.Lines(), 1)
			} else {
				assert.Empty(t, phase.Lines())
			}
		})
	}
}
