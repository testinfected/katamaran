package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunPrintsVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run(t.Context(), []string{"--version"}, &out); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if got, want := out.String(), currentVersion().String()+"\n"; got != want {
		t.Errorf("run() printed %q, want %q", got, want)
	}
}

func TestRunStopsWhenContextIsDone(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	var out bytes.Buffer
	if err := run(ctx, nil, &out); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "Started Katamaran ") || lines[1] != "Stopped Katamaran" {
		t.Errorf("run() printed %q, want a start and a stop line", out.String())
	}
}

func TestRunRejectsUnknownFlags(t *testing.T) {
	if err := run(t.Context(), []string{"--unknown"}, &bytes.Buffer{}); err == nil {
		t.Error("run() error = nil, want an error for an unknown flag")
	}
}
