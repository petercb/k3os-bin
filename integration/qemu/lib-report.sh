#!/usr/bin/env bash
# Shared reporting helpers for the run-qemu*.sh scripts. Source, do not run.
#
# In test mode the k3os init writes "K3OS_PHASE name=<n> event=<start|end|mark>
# uptime=<seconds>" lines to the serial console (see internal/phase). These
# helpers turn them into a duration table and into a useful timeout report.

# qemu_timed_out EXIT_CODE: true if the exit status of `timeout --signal=KILL
# ... qemu` means the timeout fired. GNU timeout reports 124 when it times out
# (137 = 128+SIGKILL when the command was killed, e.g. with --kill-after).
qemu_timed_out() {
    [[ "$1" -eq 124 || "$1" -eq 137 ]]
}

# Exit status the run scripts use for "QEMU was killed by the timeout".
# (2 stays "QEMU exited on its own but printed no results".)
# shellcheck disable=SC2034  # used by the sourcing scripts
EXIT_TIMEOUT=3

# phase_lines LOG: the K3OS_PHASE lines of the serial log, without CRs.
phase_lines() {
    [[ -f "$1" ]] || return 0
    grep -a '^K3OS_PHASE ' "$1" 2>/dev/null | tr -d '\r' || true
}

# last_phase_marker LOG: the last marker (without prefix), or nothing.
last_phase_marker() {
    phase_lines "$1" | tail -1 | sed 's/^K3OS_PHASE //'
}

# print_phase_table LOG: per-phase start, end and duration in seconds of guest
# uptime. Phases that never ended are flagged "(running)".
print_phase_table() {
    local lines
    lines="$(phase_lines "$1")"
    if [[ -z "${lines}" ]]; then
        echo "==> Phase timing: no phase markers found in ${1}"
        return 0
    fi

    echo "==> Phase timing (guest uptime, seconds):"
    printf '    %-34s %10s %10s %10s\n' "PHASE" "START" "END" "DURATION"
    awk '
        {
            name = ""; event = ""; up = ""
            for (i = 2; i <= NF; i++) {
                split($i, kv, "=")
                if (kv[1] == "name") name = kv[2]
                else if (kv[1] == "event") event = kv[2]
                else if (kv[1] == "uptime") up = kv[2]
            }
            if (event == "start") {
                if (!(name in seen)) { order[++n] = name; seen[name] = 1 }
                start[name] = up
            } else if (event == "end") {
                if (!(name in seen)) { order[++n] = name; seen[name] = 1 }
                stop[name] = up
            } else if (event == "mark") {
                order[++n] = name; mark[name] = up; ismark[name] = 1
            }
        }
        END {
            for (j = 1; j <= n; j++) {
                p = order[j]
                if (p in ismark) {
                    printf "    %-34s %10s %10s %10s\n", p, mark[p], "-", "(mark)"
                } else if (p in stop) {
                    printf "    %-34s %10.3f %10.3f %10.3f\n", p, start[p], stop[p], stop[p] - start[p]
                } else {
                    printf "    %-34s %10.3f %10s %10s\n", p, start[p], "-", "(running)"
                }
            }
        }
    ' <<<"${lines}"
}

# report_timeout LOG SECONDS: explain that QEMU was killed by the timeout and
# in which phase the guest was at the time.
report_timeout() {
    local log="$1" seconds="$2" last
    echo "ERROR: QEMU timed out after ${seconds} seconds (killed by timeout)."
    last="$(last_phase_marker "${log}")"
    if [[ -n "${last}" ]]; then
        echo "       Last phase marker seen: ${last}"
    else
        echo "       The serial log has no K3OS_PHASE markers: the guest never reached init tracing"
        echo "       (kernel/initramfs hang, or tracing could not write to the serial console)."
    fi
}
