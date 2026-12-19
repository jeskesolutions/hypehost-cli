package update

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"

	"golang.org/x/sys/windows"
)

// The helper waits on an inherited process handle, so its wait refers to the
// original process even if Windows later reuses the process ID.
const removeAfterExit = `
$ErrorActionPreference = 'Stop'
$handle = [Microsoft.Win32.SafeHandles.SafeWaitHandle]::new([IntPtr]([long]$env:HYPEHOST_UNINSTALL_PARENT), $true)
$waiter = [System.Threading.EventWaitHandle]::new($false, [System.Threading.EventResetMode]::ManualReset)
$waiter.SafeWaitHandle = $handle
try {
    [void]$waiter.WaitOne()
} finally {
    $waiter.Dispose()
}
$directory = $env:HYPEHOST_UNINSTALL_DIR
$target = $env:HYPEHOST_UNINSTALL_FILE
for ($attempt = 0; $attempt -lt 120; $attempt++) {
    try {
        [System.IO.File]::Delete($target)
        [System.IO.Directory]::Delete($directory)
        exit 0
    } catch [System.IO.IOException], [System.UnauthorizedAccessException] {
        [System.Threading.Thread]::Sleep(250)
    }
}
exit 1
`

func removeExecutable(root *os.Root, target string) error {
	err := root.Remove(filepath.Base(target))

	if err == nil {
		return nil
	}

	if !errors.Is(err, os.ErrPermission) && !errors.Is(err, windows.ERROR_SHARING_VIOLATION) &&
		!errors.Is(err, windows.ERROR_USER_MAPPED_FILE) {
		return err
	}

	// Windows may keep the executable mapped until exit, but the file can be
	// renamed on the same volume. Start cleanup before moving the executable
	// so a launch failure leaves the installation intact.
	stage, stageErr := os.MkdirTemp(filepath.Dir(target), ".hypehost-cli-uninstall-")

	if stageErr != nil {
		return errors.Join(err, stageErr)
	}

	pending := filepath.Join(stage, filepath.Base(target))

	if err := startRemovalHelper(stage, pending); err != nil {
		return errors.Join(err, os.Remove(stage))
	}

	return os.Rename(target, pending)
}

func startRemovalHelper(stage, pending string) error {
	systemDir, err := windows.GetSystemDirectory()

	if err != nil {
		return err
	}

	parent, err := windows.OpenProcess(windows.SYNCHRONIZE, true, uint32(os.Getpid()))

	if err != nil {
		return err
	}

	defer func() { _ = windows.CloseHandle(parent) }()
	powerShell := filepath.Join(systemDir, "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(powerShell, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", removeAfterExit)
	cmd.Dir = systemDir
	cmd.Env = []string{
		"HYPEHOST_UNINSTALL_DIR=" + stage,
		"HYPEHOST_UNINSTALL_FILE=" + pending,
		"HYPEHOST_UNINSTALL_PARENT=" + strconv.FormatUint(uint64(parent), 10),
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags:              windows.CREATE_NO_WINDOW,
		AdditionalInheritedHandles: []syscall.Handle{syscall.Handle(parent)},
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	// The helper outlives the CLI. Release our process handle without waiting.
	_ = cmd.Process.Release()

	return nil
}
