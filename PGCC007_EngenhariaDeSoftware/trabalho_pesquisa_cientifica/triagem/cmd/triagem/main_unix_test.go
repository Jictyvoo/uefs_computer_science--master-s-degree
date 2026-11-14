//go:build unix

package main

import (
	"context"
	"os"
	"syscall"
	"testing"
)

func TestInterruptContext(t *testing.T) {
	testCases := []struct {
		name   string
		signal os.Signal
	}{
		{"interrupt", os.Interrupt},
		{"terminate", syscall.SIGTERM},
		{"hangup", syscall.SIGHUP},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			ctx, stop := interruptContext(context.Background())
			defer stop()
			if err := syscall.Kill(os.Getpid(), testCase.signal.(syscall.Signal)); err != nil {
				t.Fatalf("send signal: %v", err)
			}
			<-ctx.Done()
		})
	}
}
