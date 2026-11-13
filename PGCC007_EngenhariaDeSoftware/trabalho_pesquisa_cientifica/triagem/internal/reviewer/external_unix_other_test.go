//go:build unix && !linux

package reviewer

import (
	"syscall"
	"testing"
)

func TestBindToParent(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		attr syscall.SysProcAttr
	}{
		{"zero attributes", syscall.SysProcAttr{}},
		{"process group", syscall.SysProcAttr{Setpgid: true}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := testCase.attr
			bindToParent(&got)
			if got != testCase.attr {
				t.Fatalf("bindToParent() = %+v, want %+v", got, testCase.attr)
			}
		})
	}
}
