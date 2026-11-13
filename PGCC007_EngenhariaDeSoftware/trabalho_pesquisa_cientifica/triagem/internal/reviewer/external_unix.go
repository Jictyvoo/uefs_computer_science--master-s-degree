//go:build unix

package reviewer

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

func isolate(call *exec.Cmd) {
	call.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	bindToParent(call.SysProcAttr)
	call.Cancel = func() error { return killGroup(call) }
}

func killGroup(call *exec.Cmd) error {
	if call.Process == nil {
		return nil
	}
	err := syscall.Kill(-call.Process.Pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}
