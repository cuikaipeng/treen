//go:build windows

package git

import (
	"os/exec"
	"syscall"
)

// createNoWindow (CREATE_NO_WINDOW) prevents spawning a flashing console window
// for git.exe without setting SW_HIDE, which can interfere with GUI helpers
// such as Git Credential Manager dialogs on Windows.
const createNoWindow = 0x08000000

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
}
