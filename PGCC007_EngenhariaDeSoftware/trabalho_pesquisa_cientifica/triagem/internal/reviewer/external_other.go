//go:build !unix

package reviewer

import "os/exec"

func isolate(*exec.Cmd) {}

func killGroup(*exec.Cmd) error { return nil }
