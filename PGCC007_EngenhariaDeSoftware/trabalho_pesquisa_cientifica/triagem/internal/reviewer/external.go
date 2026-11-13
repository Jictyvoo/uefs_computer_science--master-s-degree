package reviewer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

var ErrNoCommand = errors.New("reviewer command missing")

type External struct {
	Command []string
	Dir     string
	Timeout time.Duration
}

func (external External) Review(ctx context.Context, form Form) ([]byte, error) {
	const killGrace = 500 * time.Millisecond

	if len(external.Command) == 0 {
		return nil, ErrNoCommand
	}
	if external.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, external.Timeout)
		defer cancel()
	}
	// #nosec G204: the command comes from the operator invoking this tool.
	call := exec.CommandContext(ctx, external.Command[0], external.Command[1:]...)
	call.Dir = external.Dir
	call.Stdin = strings.NewReader(form.Text)
	call.WaitDelay = killGrace
	isolate(call)
	var stdout, stderr bytes.Buffer
	call.Stdout, call.Stderr = &stdout, &stderr
	runErr := call.Run()
	_ = killGroup(call)
	if errors.Is(runErr, exec.ErrWaitDelay) && call.ProcessState.Success() {
		runErr = nil
	}
	if runErr != nil {
		failure := errors.Join(runErr, context.Cause(ctx), lastLine(stderr.String()))
		return stdout.Bytes(), fmt.Errorf("run reviewer: %w", failure)
	}
	return stdout.Bytes(), nil
}

func lastLine(text string) error {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if last == "" {
		return nil
	}
	return errors.New(last)
}
