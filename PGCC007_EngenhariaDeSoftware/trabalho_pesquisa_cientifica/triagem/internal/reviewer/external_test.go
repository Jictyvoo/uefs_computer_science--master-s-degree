package reviewer

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeScript(tb testing.TB, body string) string {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "reviewer.sh")
	if err := os.WriteFile(path, []byte(body+"\n"), 0o600); err != nil {
		tb.Fatalf("write script: %v", err)
	}
	return path
}

func TestExternalReview(t *testing.T) {
	t.Parallel()

	workDir := t.TempDir()
	realWorkDir, err := filepath.EvalSymlinks(workDir)
	if err != nil {
		t.Fatalf("resolve work dir: %v", err)
	}
	testCases := []struct {
		name          string
		command       []string
		dir           string
		timeout       time.Duration
		isCancelled   bool
		text          string
		want          string
		wantErr       error
		wantExit      bool
		wantMessage   string
		wantNoMessage string
	}{
		{
			name:    "answer printed on stdout",
			command: []string{"sh", writeScript(t, `cat >/dev/null; echo '{"a":"1"}'`)},
			text:    "article",
			want:    "{\"a\":\"1\"}\n",
		},
		{
			name:    "form text is sent on stdin",
			command: []string{"sh", writeScript(t, `cat`)},
			text:    "Title: Crop\nBody",
			want:    "Title: Crop\nBody",
		},
		{
			name:    "command runs in the working directory",
			command: []string{"sh", writeScript(t, `pwd -P`)},
			dir:     workDir,
			want:    realWorkDir + "\n",
		},
		{
			name:    "timeout not reached",
			command: []string{"sh", writeScript(t, `echo done`)},
			timeout: time.Minute,
			want:    "done\n",
		},
		{
			name: "failure keeps stdout and reports the last stderr line",
			command: []string{
				"sh", writeScript(t, "echo partial; echo first >&2; echo boom >&2; exit 4"),
			},
			want:          "partial\n",
			wantExit:      true,
			wantMessage:   "boom",
			wantNoMessage: "first",
		},
		{
			name:     "failure without stderr",
			command:  []string{"sh", writeScript(t, `exit 3`)},
			wantExit: true,
		},
		{
			name:     "timeout stops the command",
			command:  []string{"sh", writeScript(t, `exec sleep 30`)},
			timeout:  50 * time.Millisecond,
			wantErr:  context.DeadlineExceeded,
			wantExit: true,
		},
		{
			name:        "cancelled context",
			command:     []string{"sh", writeScript(t, `cat`)},
			isCancelled: true,
			wantErr:     context.Canceled,
		},
		{
			name:    "command not found",
			command: []string{filepath.Join(workDir, "missing")},
			wantErr: fs.ErrNotExist,
		},
		{
			name:    "no command",
			wantErr: ErrNoCommand,
		},
		{
			name:    "empty command",
			command: []string{},
			wantErr: ErrNoCommand,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if testCase.isCancelled {
				cancel()
			}
			reviewer := External{
				Command: testCase.command, Dir: testCase.dir, Timeout: testCase.timeout,
			}
			got, err := reviewer.Review(ctx, Form{Text: testCase.text})
			if isFailure := testCase.wantErr != nil ||
				testCase.wantExit; (err != nil) != isFailure {
				t.Fatalf("err = %v, want failure %v", err, isFailure)
			}
			if testCase.wantErr != nil && !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			var exitErr *exec.ExitError
			if testCase.wantExit && !errors.As(err, &exitErr) {
				t.Fatalf("err = %v, want an exit error", err)
			}
			if string(got) != testCase.want {
				t.Fatalf("got = %q, want %q", got, testCase.want)
			}
			assertMessage(t, err, testCase.wantMessage, testCase.wantNoMessage)
		})
	}
}

func assertMessage(tb testing.TB, err error, contains, excludes string) {
	tb.Helper()
	if contains == "" && excludes == "" {
		return
	}
	text := err.Error()
	if contains != "" && !strings.Contains(text, contains) {
		tb.Fatalf("error %q lacks %q", text, contains)
	}
	if excludes != "" && strings.Contains(text, excludes) {
		tb.Fatalf("error %q contains %q", text, excludes)
	}
}
