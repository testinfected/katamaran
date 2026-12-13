package logging

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestJSONFormatWritesOneObjectPerLine(t *testing.T) {
	var out bytes.Buffer
	logger, err := New(&out, FormatJSON, LevelInfo)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	logger.Info("Started Katamaran", "version", "v0.1.0")
	logger.WithValues("controller", "application").Info("Reconciled Application", "name", "shop")

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2: %q", len(lines), out.String())
	}
	var entry map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &entry); err != nil {
		t.Fatalf("line %q is not JSON: %v", lines[1], err)
	}
	for key, want := range map[string]any{
		"level":      "info",
		"msg":        "Reconciled Application",
		"controller": "application",
		"name":       "shop",
	} {
		if entry[key] != want {
			t.Errorf("%s = %v, want %v, in %q", key, entry[key], want, lines[1])
		}
	}
	if _, ok := entry["time"]; !ok {
		t.Errorf("no time in %q", lines[1])
	}
}

func TestTextFormatWritesReadableLines(t *testing.T) {
	var out bytes.Buffer
	logger, err := New(&out, FormatText, LevelInfo)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	logger.Info("Started Katamaran", "version", "v0.1.0")

	if got := out.String(); !strings.Contains(got, "INFO") || !strings.Contains(got, "Started Katamaran") || !strings.Contains(got, "version=v0.1.0") {
		t.Errorf("got %q, want a text line with the level, message and values", got)
	}
}

func TestAutoFormatWritesJSONOutsideATerminal(t *testing.T) {
	var out bytes.Buffer
	logger, err := New(&out, FormatAuto, LevelInfo)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	logger.Info("Started Katamaran")

	if !json.Valid(bytes.TrimSpace(out.Bytes())) {
		t.Errorf("got %q, want JSON", out.String())
	}
}

func TestDebugLevelShowsEveryVerbosityAsDebug(t *testing.T) {
	var out bytes.Buffer
	logger, err := New(&out, FormatJSON, LevelDebug)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	for _, v := range []int{1, 4, 10} {
		logger.V(v).Info("Watched Deployment")
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3: %q", len(lines), out.String())
	}
	for _, line := range lines {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil || entry["level"] != "debug" {
			t.Errorf("got %q, want a debug line", line)
		}
	}
}

func TestInfoLevelHidesVerboseLogs(t *testing.T) {
	var out bytes.Buffer
	logger, err := New(&out, FormatJSON, LevelInfo)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	logger.V(1).Info("Watched Deployment")

	if out.Len() > 0 {
		t.Errorf("got %q, want nothing", out.String())
	}
}

func TestFlagsAcceptOnlyKnownValues(t *testing.T) {
	format := FormatAuto
	if err := format.Set("json"); err != nil || format != FormatJSON {
		t.Errorf("Format.Set(json) = %v, format %q, want no error and json", err, format)
	}
	if err := format.Set("xml"); err == nil || format != FormatJSON {
		t.Errorf("Format.Set(xml) = %v, format %q, want an error and json unchanged", err, format)
	}

	level := LevelInfo
	if err := level.Set("debug"); err != nil || level != LevelDebug {
		t.Errorf("Level.Set(debug) = %v, level %q, want no error and debug", err, level)
	}
	if err := level.Set("chatty"); err == nil || level != LevelDebug {
		t.Errorf("Level.Set(chatty) = %v, level %q, want an error and debug unchanged", err, level)
	}
}

func TestInvalidSettingsAreRejected(t *testing.T) {
	if _, err := New(&bytes.Buffer{}, Format("xml"), LevelInfo); err == nil {
		t.Error("New() with format xml: error = nil, want an error")
	}
	if _, err := New(&bytes.Buffer{}, FormatJSON, Level("chatty")); err == nil {
		t.Error("New() with level chatty: error = nil, want an error")
	}
}
