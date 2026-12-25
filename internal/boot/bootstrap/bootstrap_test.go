//go:build linux

package bootstrap

import (
	"errors"
	"os"
	"testing"

	"github.com/petercb/k3os-bin/internal/phase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// SetupEtc
// ---------------------------------------------------------------------------

func TestSetupEtc_Success(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	copyDirCalled := false
	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd, CopyDir: func(src, dst string) error {
		copyDirCalled = true
		assert.Equal(t, "/usr/etc", src)
		assert.Equal(t, "/etc", dst)
		return nil
	}}

	fs.On("MkdirAll", "/etc", os.FileMode(0o755)).Return(nil)
	fs.On("MkdirAll", "/proc", os.FileMode(0o755)).Return(nil)
	mnt.On("ForceMount", "none", "/etc", "tmpfs", "").Return(nil)
	mnt.On("ForceMount", "none", "/proc", "proc", "").Return(nil)

	err := b.SetupEtc()
	require.NoError(t, err)
	assert.True(t, copyDirCalled)

	fs.AssertExpectations(t)
	mnt.AssertExpectations(t)
}

func TestSetupEtc_MkdirEtcFails(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd}

	fs.On("MkdirAll", "/etc", os.FileMode(0o755)).Return(errors.New("mkdir etc failed"))

	err := b.SetupEtc()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "mkdir etc failed")
}

func TestSetupEtc_MountEtcFails(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd}

	fs.On("MkdirAll", "/etc", os.FileMode(0o755)).Return(nil)
	fs.On("MkdirAll", "/proc", os.FileMode(0o755)).Return(nil)
	mnt.On("ForceMount", "none", "/etc", "tmpfs", "").Return(errors.New("mount failed"))

	err := b.SetupEtc()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "mount failed")
}

// ---------------------------------------------------------------------------
// SetupModules
// ---------------------------------------------------------------------------

func TestSetupModules_BothExist(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd, KernelVersion: "5.15.0"}

	fs.On("Stat", ".base/lib/modules/5.15.0").Return(fakeFileInfo{}, nil)
	mnt.On("Mount", ".base/lib/modules", "/lib/modules", "", "bind").Return(nil)

	fs.On("Stat", ".base/lib/firmware").Return(fakeFileInfo{}, nil)
	mnt.On("Mount", ".base/lib/firmware", "/lib/firmware", "", "bind").Return(nil)

	err := b.SetupModules()
	require.NoError(t, err)

	fs.AssertExpectations(t)
	mnt.AssertExpectations(t)
}

func TestSetupModules_NeitherExist(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd, KernelVersion: "5.15.0"}

	fs.On("Stat", ".base/lib/modules/5.15.0").Return(nil, os.ErrNotExist)
	fs.On("Stat", ".base/lib/firmware").Return(nil, os.ErrNotExist)

	err := b.SetupModules()
	require.NoError(t, err)

	mnt.AssertNotCalled(t, "Mount", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSetupModules_ModulesBindFails(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd, KernelVersion: "5.15.0"}

	fs.On("Stat", ".base/lib/modules/5.15.0").Return(fakeFileInfo{}, nil)
	mnt.On("Mount", ".base/lib/modules", "/lib/modules", "", "bind").Return(errors.New("bind failed"))

	err := b.SetupModules()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "bind failed")
}

// ---------------------------------------------------------------------------
// SetupUsers
// ---------------------------------------------------------------------------

func TestSetupUsers_Success(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd}

	// replaceInFile reads /etc/passwd then writes it back with replacement
	fs.On("ReadFile", "/etc/passwd").Return([]byte("root:x:0:0:root:/root:/bin/ash\n"), nil)
	fs.On("WriteFile", "/etc/passwd", mock.AnythingOfType("[]uint8"), os.FileMode(0o644)).Return(nil)

	// mkdir /home
	fs.On("MkdirAll", "/home", os.FileMode(0o755)).Return(nil)

	// appendLine calls for /etc/group, /etc/shadow
	fs.On("ReadFile", "/etc/group").Return([]byte("root:x:0:\n"), nil)
	fs.On("WriteFile", "/etc/group", mock.AnythingOfType("[]uint8"), os.FileMode(0o644)).Return(nil)
	fs.On("ReadFile", "/etc/shadow").Return([]byte("root:!:::::::\n"), nil)
	fs.On("WriteFile", "/etc/shadow", mock.AnythingOfType("[]uint8"), os.FileMode(0o644)).Return(nil)

	// mkdir rancher home
	fs.On("MkdirAll", "/home/rancher", os.FileMode(0o755)).Return(nil)

	err := b.SetupUsers()
	require.NoError(t, err)

	fs.AssertExpectations(t)
}

func TestSetupUsers_ReplaceShellFails(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd}

	fs.On("ReadFile", "/etc/passwd").Return(nil, errors.New("read failed"))

	err := b.SetupUsers()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read failed")
}

// ---------------------------------------------------------------------------
// SetupRC
// ---------------------------------------------------------------------------

func TestSetupRC_Success(t *testing.T) {
	t.Parallel()

	called := false
	b := &Bootstrapper{
		RCRunner: func() error {
			called = true
			return nil
		},
	}

	err := b.SetupRC()
	require.NoError(t, err)
	assert.True(t, called)
}

func TestSetupRC_Fails(t *testing.T) {
	t.Parallel()

	b := &Bootstrapper{
		RCRunner: func() error {
			return errors.New("rc failed")
		},
	}

	err := b.SetupRC()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rc failed")
}

// ---------------------------------------------------------------------------
// SetupDirs
// ---------------------------------------------------------------------------

func TestSetupDirs_Success(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd}

	fs.On("MkdirAll", "/run/k3os", os.FileMode(0o755)).Return(nil)

	err := b.SetupDirs()
	require.NoError(t, err)

	fs.AssertExpectations(t)
}

func TestSetupDirs_Fails(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd}

	fs.On("MkdirAll", "/run/k3os", os.FileMode(0o755)).Return(errors.New("mkdir failed"))

	err := b.SetupDirs()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "mkdir failed")
}

// ---------------------------------------------------------------------------
// SetupKernel
// ---------------------------------------------------------------------------

func TestSetupKernel_SquashfsExists(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd, KernelVersion: "5.15.0"}

	kernelPath := "/k3os/system/kernel/5.15.0/kernel.squashfs"
	fs.On("Stat", kernelPath).Return(fakeFileInfo{}, nil)
	fs.On("MkdirAll", "/run/k3os/kernel", os.FileMode(0o755)).Return(nil)
	fs.On("MkdirAll", "/usr/lib/modules", os.FileMode(0o755)).Return(nil)
	fs.On("MkdirAll", "/usr/lib/firmware", os.FileMode(0o755)).Return(nil)
	mnt.On("Mount", kernelPath, "/run/k3os/kernel", "squashfs", "ro").Return(nil)
	mnt.On("Mount", "/run/k3os/kernel/lib/modules", "/usr/lib/modules", "", "bind").Return(nil)
	mnt.On("Mount", "/run/k3os/kernel/lib/firmware", "/usr/lib/firmware", "", "bind").Return(nil)

	err := b.SetupKernel()
	require.NoError(t, err)

	fs.AssertExpectations(t)
	mnt.AssertExpectations(t)
}

func TestSetupKernel_SquashfsNotExists(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd, KernelVersion: "5.15.0"}

	kernelPath := "/k3os/system/kernel/5.15.0/kernel.squashfs"
	basePath := "/.base/k3os/system/kernel/5.15.0/kernel.squashfs"
	fs.On("Stat", kernelPath).Return(nil, os.ErrNotExist)
	fs.On("Stat", basePath).Return(nil, os.ErrNotExist)

	err := b.SetupKernel()
	require.NoError(t, err)

	mnt.AssertNotCalled(t, "Mount", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSetupKernel_MountSquashfsFails(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd, KernelVersion: "5.15.0"}

	kernelPath := "/k3os/system/kernel/5.15.0/kernel.squashfs"
	fs.On("Stat", kernelPath).Return(fakeFileInfo{}, nil)
	fs.On("MkdirAll", "/run/k3os/kernel", os.FileMode(0o755)).Return(nil)
	fs.On("MkdirAll", "/usr/lib/modules", os.FileMode(0o755)).Return(nil)
	fs.On("MkdirAll", "/usr/lib/firmware", os.FileMode(0o755)).Return(nil)
	mnt.On("Mount", kernelPath, "/run/k3os/kernel", "squashfs", "ro").Return(errors.New("mount squashfs failed"))

	err := b.SetupKernel()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "mount squashfs failed")
}

// ---------------------------------------------------------------------------
// SetupConfig
// ---------------------------------------------------------------------------

func TestSetupConfig_LocalMode(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd, ConfigRunner: func() error {
		t.Fatal("ConfigRunner should not be called in local mode")
		return nil
	}}

	err := b.SetupConfig("local")
	require.NoError(t, err)

	cmd.AssertNotCalled(t, "Run", mock.Anything)
}

func TestSetupConfig_NonLocalMode(t *testing.T) {
	t.Parallel()

	called := false
	b := &Bootstrapper{
		ConfigRunner: func() error {
			called = true
			return nil
		},
	}

	err := b.SetupConfig("live")
	require.NoError(t, err)
	assert.True(t, called)
}

func TestSetupConfig_RunFails(t *testing.T) {
	t.Parallel()

	b := &Bootstrapper{
		ConfigRunner: func() error {
			return errors.New("config failed")
		},
	}

	err := b.SetupConfig("disk")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "config failed")
}

// ---------------------------------------------------------------------------
// Run
// ---------------------------------------------------------------------------

func TestRun_AllStepsSucceed(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{
		FS:            fs,
		Mounter:       mnt,
		Cmd:           cmd,
		CopyDir:       func(_, _ string) error { return nil },
		RCRunner:      func() error { return nil },
		ConfigRunner:  func() error { return nil },
		KernelVersion: "5.15.0",
		Mode:          "live",
	}

	// SetupEtc
	fs.On("MkdirAll", "/etc", os.FileMode(0o755)).Return(nil)
	fs.On("MkdirAll", "/proc", os.FileMode(0o755)).Return(nil)
	mnt.On("ForceMount", "none", "/etc", "tmpfs", "").Return(nil)
	mnt.On("ForceMount", "none", "/proc", "proc", "").Return(nil)

	// SetupModules
	fs.On("Stat", ".base/lib/modules/5.15.0").Return(nil, os.ErrNotExist)
	fs.On("Stat", ".base/lib/firmware").Return(nil, os.ErrNotExist)

	// SetupUsers (pure Go file manipulation)
	fs.On("ReadFile", "/etc/passwd").Return([]byte("root:x:0:0:root:/root:/bin/ash\n"), nil)
	fs.On("WriteFile", "/etc/passwd", mock.AnythingOfType("[]uint8"), os.FileMode(0o644)).Return(nil)
	fs.On("MkdirAll", "/home", os.FileMode(0o755)).Return(nil)
	fs.On("ReadFile", "/etc/group").Return([]byte("root:x:0:\n"), nil)
	fs.On("WriteFile", "/etc/group", mock.AnythingOfType("[]uint8"), os.FileMode(0o644)).Return(nil)
	fs.On("ReadFile", "/etc/shadow").Return([]byte("root:!:::::::\n"), nil)
	fs.On("WriteFile", "/etc/shadow", mock.AnythingOfType("[]uint8"), os.FileMode(0o644)).Return(nil)
	fs.On("MkdirAll", "/home/rancher", os.FileMode(0o755)).Return(nil)

	// SetupRC uses RCRunner (wired above as no-op)

	// SetupDirs
	fs.On("MkdirAll", "/run/k3os", os.FileMode(0o755)).Return(nil)

	// SetupKernel
	kernelPath := "/k3os/system/kernel/5.15.0/kernel.squashfs"
	basePath := "/.base/k3os/system/kernel/5.15.0/kernel.squashfs"
	fs.On("Stat", kernelPath).Return(nil, os.ErrNotExist)
	fs.On("Stat", basePath).Return(nil, os.ErrNotExist)

	// SetupConfig uses ConfigRunner (wired above as no-op)

	err := b.Run()
	require.NoError(t, err)

	fs.AssertExpectations(t)
	mnt.AssertExpectations(t)
	cmd.AssertExpectations(t)
}

func TestRun_StopsOnFirstError(t *testing.T) {
	t.Parallel()

	fs := &MockFileSystem{}
	mnt := &MockMounter{}
	cmd := &MockCommandRunner{}

	b := &Bootstrapper{FS: fs, Mounter: mnt, Cmd: cmd, KernelVersion: "5.15.0", Mode: "live"}

	// SetupEtc fails immediately
	fs.On("MkdirAll", "/etc", os.FileMode(0o755)).Return(errors.New("etc failed"))

	err := b.Run()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "etc failed")

	// No other methods should have been called
	mnt.AssertNotCalled(t, "Mount", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	cmd.AssertNotCalled(t, "Run", mock.Anything)
}

// Not parallel: uses the process-wide phase tracer.
func TestRun_RecordsPhaseMarkers(t *testing.T) {
	phase.Enable()
	t.Cleanup(phase.Disable)

	fs := &MockFileSystem{}
	b := &Bootstrapper{FS: fs, Mounter: &MockMounter{}, Cmd: &MockCommandRunner{}, KernelVersion: "5.15.0"}
	fs.On("MkdirAll", "/etc", os.FileMode(0o755)).Return(errors.New("etc failed"))

	require.Error(t, b.Run())

	lines := phase.Lines()
	require.Len(t, lines, 2, "start and end are recorded even when the step fails")
	assert.Contains(t, lines[0], "name=bootstrap.SetupEtc event=start")
	assert.Contains(t, lines[1], "name=bootstrap.SetupEtc event=end")
}
