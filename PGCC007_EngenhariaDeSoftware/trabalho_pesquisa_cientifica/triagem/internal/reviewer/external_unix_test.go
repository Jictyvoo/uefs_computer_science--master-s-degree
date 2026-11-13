//go:build unix

package reviewer

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func isAlive(pid int) bool {
	if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
		return false
	}
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	if err != nil {
		return true
	}
	state := stat[strings.LastIndexByte(string(stat), ')')+2]
	return state != 'Z'
}

func waitGone(pid int) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for isAlive(pid) {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
	return true
}

func readPID(tb testing.TB, path string) int {
	tb.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		tb.Fatalf("read pid file: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil {
		tb.Fatalf("parse pid %q: %v", content, err)
	}
	tb.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	return pid
}

func TestExternalReviewKillsProcessGroup(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
	}{
		{
			name: "background child holds stdout",
			body: `sleep 30 & echo $! >"$1"; wait`,
		},
		{
			name: "grandchild two levels down",
			body: `sh -c 'sleep 30 & echo $! >"$1"; wait' sh "$1"; wait`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			pidFile := filepath.Join(t.TempDir(), "pid")
			reviewer := External{
				Command: []string{"sh", writeScript(t, testCase.body), pidFile},
				Timeout: time.Second,
			}
			start := time.Now()
			_, err := reviewer.Review(context.Background(), Form{})
			elapsed := time.Since(start)
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("err = %v, want %v", err, context.DeadlineExceeded)
			}
			pid := readPID(t, pidFile)
			if elapsed > 3*time.Second {
				t.Fatalf("Review() took %v, want about the 1s timeout", elapsed)
			}
			if !waitGone(pid) {
				t.Fatalf("grandchild %d is still running", pid)
			}
		})
	}
}

func TestExternalReviewReapsLeftoverHelper(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "helper keeps stdout open after exit zero",
			body: `sleep 30 & echo $! >"$1"; echo '{"a":1}'; exit 0`,
			want: "{\"a\":1}\n",
		},
		{
			name: "helper detached from stdout",
			body: `sleep 30 >/dev/null 2>&1 & echo $! >"$1"; echo '{"a":1}'; exit 0`,
			want: "{\"a\":1}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			pidFile := filepath.Join(t.TempDir(), "pid")
			reviewer := External{
				Command: []string{"sh", writeScript(t, testCase.body), pidFile},
			}
			got, err := reviewer.Review(context.Background(), Form{})
			if err != nil {
				t.Fatalf("Review() err = %v, want nil", err)
			}
			if string(got) != testCase.want {
				t.Fatalf("got = %q, want %q", got, testCase.want)
			}
			pid := readPID(t, pidFile)
			if !waitGone(pid) {
				t.Fatalf("helper %d is still running", pid)
			}
		})
	}
}
