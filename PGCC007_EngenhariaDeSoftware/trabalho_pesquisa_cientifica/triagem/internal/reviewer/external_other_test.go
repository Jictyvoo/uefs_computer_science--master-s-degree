//go:build !unix

package reviewer

import (
	"os/exec"
	"testing"
)

func TestKillGroup(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		cmd  *exec.Cmd
	}{
		{"unstarted command", exec.Command("reviewer")},
		{"nil command", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			isolate(testCase.cmd)
			if err := killGroup(testCase.cmd); err != nil {
				t.Fatalf("killGroup() = %v, want nil", err)
			}
		})
	}
}
