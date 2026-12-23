//go:build e2e_coverage

package main

import (
	"os"
	"os/signal"
)

func init() {
	// The E2E harness interrupts serve after its assertions. A normal exit
	// lets Go write the subprocess's coverage counters.
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	go func() {
		<-interrupt
		os.Exit(0)
	}()
}
