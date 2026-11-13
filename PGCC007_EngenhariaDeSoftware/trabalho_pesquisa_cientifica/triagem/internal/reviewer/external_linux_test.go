//go:build linux

package reviewer

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

const helperPIDFile = "REVIEWER_HELPER_PID_FILE"

func TestExternalHelperProcess(t *testing.T) {
	pidFile := os.Getenv(helperPIDFile)
	if pidFile == "" {
		t.Skip("runs only as a child of TestExternalReviewDiesWithParent")
	}
	script := writeScript(t, `echo $$ >"$1.tmp"; mv "$1.tmp" "$1"; exec sleep 30`)
	reviewer := External{Command: []string{"sh", script, pidFile}}
	_, _ = reviewer.Review(context.Background(), Form{})
}

func waitForFile(tb testing.TB, path string) {
	tb.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		select {
		case <-ctx.Done():
			tb.Fatalf("file %s was not created", path)
		case <-ticker.C:
		}
	}
}

func TestExternalReviewDiesWithParent(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		signal syscall.Signal
	}{
		{name: "parent killed", signal: syscall.SIGKILL},
		{name: "parent terminated", signal: syscall.SIGTERM},
		{name: "parent hung up", signal: syscall.SIGHUP},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			pidFile := filepath.Join(t.TempDir(), "pid")
			parent := exec.Command(os.Args[0], "-test.run=^TestExternalHelperProcess$")
			parent.Env = append(os.Environ(), helperPIDFile+"="+pidFile)
			if err := parent.Start(); err != nil {
				t.Fatalf("start parent: %v", err)
			}
			t.Cleanup(func() { _ = parent.Process.Kill(); _ = parent.Wait() })
			waitForFile(t, pidFile)
			pid := readPID(t, pidFile)
			if err := parent.Process.Signal(testCase.signal); err != nil {
				t.Fatalf("signal parent: %v", err)
			}
			_ = parent.Wait()
			if !waitGone(pid) {
				t.Fatalf("reviewer command %d outlived its parent", pid)
			}
		})
	}
}
