package main

import (
	"errors"
	"testing"
)

func TestMainExecution(t *testing.T) {
	origExec, origExit := execute, osExit
	defer func() { execute, osExit = origExec, origExit }()

	var exited int
	osExit = func(code int) { exited = code }

	execute = func() error { return nil }
	main()
	if exited != 0 {
		t.Fatalf("expected 0 exit, got %d", exited)
	}

	execute = func() error { return errors.New("boom") }
	main()
	if exited != 1 {
		t.Fatalf("expected 1 exit, got %d", exited)
	}
}
