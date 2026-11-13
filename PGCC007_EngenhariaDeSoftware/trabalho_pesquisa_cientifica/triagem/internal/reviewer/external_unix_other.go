//go:build unix && !linux

package reviewer

import "syscall"

func bindToParent(*syscall.SysProcAttr) {}
