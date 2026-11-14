package main

import (
	"fmt"
)

func (application app) say(format string, args ...any) error {
	if _, err := fmt.Fprintf(application.stdout, format, args...); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}
