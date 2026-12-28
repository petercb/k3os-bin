#!/usr/bin/env bash
# Tests for lib-report.sh. Run with: make test-qemu-scripts
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib-report.sh
source "${SCRIPT_DIR}/lib-report.sh"

FAILURES=0
TMP="$(mktemp -d)"
trap 'rm -rf "${TMP}"' EXIT

assert_contains() { # name haystack needle
    if grep -qF -- "$3" <<<"$2"; then
        echo "ok   - $1"
    else
        echo "FAIL - $1: expected to find '$3' in:"
        echo "$2"
        FAILURES=$((FAILURES + 1))
    fi
}

assert_not_contains() { # name haystack needle
    if grep -qF -- "$3" <<<"$2"; then
        echo "FAIL - $1: did not expect '$3' in:"
        echo "$2"
        FAILURES=$((FAILURES + 1))
    else
        echo "ok   - $1"
    fi
}

assert_equals() { # name actual expected
    if [[ "$2" == "$3" ]]; then
        echo "ok   - $1"
    else
        echo "FAIL - $1: expected '$3', got '$2'"
        FAILURES=$((FAILURES + 1))
    fi
}

# Serial logs contain escape sequences and CRLF line endings.
LOG="${TMP}/serial.log"
printf 'c\033[?7l\033[2J[    1.5] kvm_intel: VMX not supported\r\n' >"${LOG}"
printf 'K3OS_PHASE name=prechroot.start event=mark uptime=4.100\r\n' >>"${LOG}"
printf 'K3OS_PHASE name=bootstrap.SetupRC event=start uptime=10.000\r\n' >>"${LOG}"
printf 'K3OS_PHASE name=bootstrap.SetupRC event=end uptime=410.250\r\n' >>"${LOG}"
printf 'K3OS_PHASE name=init.mode_detection event=start uptime=411.000\r\n' >>"${LOG}"

out="$(print_phase_table "${LOG}")"
assert_contains "table lists a completed phase with its duration" "${out}" "bootstrap.SetupRC"
assert_contains "duration is end minus start" "${out}" "400.250"
assert_contains "marks are shown" "${out}" "prechroot.start"
assert_contains "unfinished phase is flagged" "${out}" "init.mode_detection"
assert_contains "unfinished phase has no end" "${out}" "(running)"

out="$(print_phase_table "${TMP}/does-not-exist.log")"
assert_contains "missing log is reported, not fatal" "${out}" "no phase markers"

: >"${TMP}/empty.log"
out="$(print_phase_table "${TMP}/empty.log")"
assert_contains "log without markers is reported" "${out}" "no phase markers"

out="$(last_phase_marker "${LOG}")"
assert_contains "last marker is the final line" "${out}" "name=init.mode_detection event=start"
out="$(last_phase_marker "${TMP}/empty.log")"
assert_equals "no marker when none present" "${out}" ""

for code in 124 137; do
    qemu_timed_out "${code}" && r=yes || r=no
    assert_equals "exit ${code} means timeout" "${r}" "yes"
done
for code in 0 1 2 130; do
    qemu_timed_out "${code}" && r=yes || r=no
    assert_equals "exit ${code} is not a timeout" "${r}" "no"
done

out="$(report_timeout "${LOG}" 600)"
assert_contains "timeout message names the limit" "${out}" "QEMU timed out after 600 seconds"
assert_contains "timeout message names the last phase" "${out}" "init.mode_detection"
out="$(report_timeout "${TMP}/empty.log" 600)"
assert_contains "timeout without markers says so" "${out}" "no K3OS_PHASE markers"
assert_not_contains "timeout is not reported as a crash" "${out}" "No test results"

# Disk mode pivots into the disk root and runs the init phases a second time, so
# the same phase name appears more than once. Each occurrence is its own row.
REPEAT_LOG="${TMP}/repeat.log"
{
    printf 'K3OS_PHASE name=postchroot.start event=mark uptime=4.000\r\n'
    printf 'K3OS_PHASE name=rc.hotplug event=start uptime=5.000\r\n'
    printf 'K3OS_PHASE name=rc.hotplug event=end uptime=105.500\r\n'
    printf 'K3OS_PHASE name=postchroot.start event=mark uptime=110.000\r\n'
    printf 'K3OS_PHASE name=rc.hotplug event=start uptime=111.000\r\n'
    printf 'K3OS_PHASE name=rc.hotplug event=end uptime=112.250\r\n'
} >"${REPEAT_LOG}"
out="$(print_phase_table "${REPEAT_LOG}")"
assert_equals "repeated phases give one row per occurrence" "$(grep -c 'rc.hotplug' <<<"${out}")" "2"
assert_contains "first occurrence keeps its own duration" "${out}" "100.500"
assert_contains "second occurrence keeps its own duration" "${out}" "1.250"
assert_equals "repeated marks give one row per occurrence" "$(grep -c 'postchroot.start' <<<"${out}")" "2"
assert_contains "second mark keeps its own uptime" "${out}" "110.000"

# The kernel passes dot-free NAME=value arguments to init as environment
# variables; every run script must use that to switch phase tracing on.
for script in run-qemu.sh run-qemu-disk.sh run-qemu-disk-mbr.sh; do
    if grep -q -- '-append .*K3OS_PHASE_TRACE=1' "${SCRIPT_DIR}/${script}"; then
        echo "ok   - ${script} enables phase tracing"
    else
        echo "FAIL - ${script} does not pass K3OS_PHASE_TRACE=1 on the kernel command line"
        FAILURES=$((FAILURES + 1))
    fi
done

if ((FAILURES > 0)); then
    echo "${FAILURES} failure(s)"
    exit 1
fi
echo "all lib-report tests passed"
