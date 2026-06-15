package main

import (
	"bytes"
	"testing"
)

func TestRunDefault(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, &out); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if got, want := out.String(), "bkt release smoke ok\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestRunVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--version"}, &out); err != nil {
		t.Fatalf("run(--version) error = %v", err)
	}
	if got := out.String(); got == "" {
		t.Fatal("expected version output")
	}
}
