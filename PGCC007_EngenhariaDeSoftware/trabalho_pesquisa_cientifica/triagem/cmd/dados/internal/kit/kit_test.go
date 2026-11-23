package kit

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

type probe struct {
	modes  []Mode
	target string
}

func (state *probe) command(failure error) Command {
	return Command{
		Name:  "probe",
		Usage: "records the mode",
		Flags: func(set *flag.FlagSet) { set.StringVar(&state.target, "target", "", "target") },
		Run: func(_ context.Context, mode Mode, out io.Writer) error {
			state.modes = append(state.modes, mode)
			_, err := fmt.Fprintf(out, "target=%s\n", state.target)
			return errors.Join(failure, err)
		},
	}
}

func TestDispatch(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		args       []string
		failure    error
		wantCode   int
		wantModes  []Mode
		wantStdout string
		wantStderr string
	}{
		{
			name:       "plan by default",
			args:       []string{"probe", "-target", "x"},
			wantModes:  []Mode{ModePlan},
			wantStdout: "target=x\n",
		},
		{
			name:       "explicit dry run",
			args:       []string{"probe", "--dry-run"},
			wantModes:  []Mode{ModePlan},
			wantStdout: "target=\n",
		},
		{
			name:       "apply",
			args:       []string{"probe", "--apply", "-target", "y"},
			wantModes:  []Mode{ModeApply},
			wantStdout: "target=y\n",
		},
		{
			name:       "both modes",
			args:       []string{"probe", "--apply", "--dry-run"},
			wantCode:   2,
			wantStderr: "exclusive",
		},
		{name: "no command", wantCode: 2, wantStderr: "usage: dados"},
		{name: "unknown command", args: []string{"other"}, wantCode: 2, wantStderr: "probe"},
		{name: "bad flag", args: []string{"probe", "--nope"}, wantCode: 2, wantStderr: "not defined"},
		{
			name:       "positional before flag",
			args:       []string{"probe", "extra", "--apply"},
			wantCode:   2,
			wantStderr: "unexpected",
		},
		{
			name:       "positional after flags",
			args:       []string{"probe", "-target", "x", "extra"},
			wantCode:   2,
			wantStderr: "unexpected",
		},
		{name: "short help", args: []string{"probe", "-h"}, wantStderr: "Usage of probe"},
		{name: "long help", args: []string{"probe", "-help"}, wantStderr: "-target"},
		{
			name:       "command failure",
			args:       []string{"probe"},
			failure:    errors.New("boom"),
			wantCode:   1,
			wantModes:  []Mode{ModePlan},
			wantStdout: "target=\n",
			wantStderr: "failed: boom",
		},
		{
			name:       "usage failure",
			args:       []string{"probe"},
			failure:    fmt.Errorf("need flag: %w", ErrUsage),
			wantCode:   2,
			wantModes:  []Mode{ModePlan},
			wantStdout: "target=\n",
			wantStderr: "failed: need flag",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			state := &probe{}
			var stdout, stderr bytes.Buffer
			streams := Streams{Out: &stdout, Err: &stderr}
			code := Main(context.Background(), testCase.args, streams, state.command(testCase.failure))
			if code != testCase.wantCode {
				t.Fatalf("code = %d, want %d (stderr %q)", code, testCase.wantCode, stderr.String())
			}
			if !slices.Equal(state.modes, testCase.wantModes) {
				t.Fatalf("modes = %v, want %v", state.modes, testCase.wantModes)
			}
			if stdout.String() != testCase.wantStdout {
				t.Fatalf("stdout = %q, want %q", stdout.String(), testCase.wantStdout)
			}
			if !strings.Contains(stderr.String(), testCase.wantStderr) {
				t.Fatalf("stderr = %q, want to contain %q", stderr.String(), testCase.wantStderr)
			}
		})
	}
}

func TestPrintCounts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		counts map[string]int
		want   string
	}{
		{
			"sorted keys",
			map[string]int{"written": 3, "files": 5, "applied": 0},
			"applied=0 files=5 written=3\n",
		},
		{"empty", nil, "\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			PrintCounts(&out, testCase.counts)
			if out.String() != testCase.want {
				t.Fatalf("PrintCounts() = %q, want %q", out.String(), testCase.want)
			}
		})
	}
}
