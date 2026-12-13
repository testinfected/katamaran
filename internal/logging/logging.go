// Package logging sets up Katamaran's logs: a logr.Logger, as
// controller-runtime expects, over log/slog, with Charm's log as the handler
// (ADR-0012).
package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"charm.land/log/v2"
	"github.com/go-logr/logr"
)

// Format is the format a logger writes in. It is a flag.Value.
type Format string

// The formats a logger can write.
const (
	// FormatAuto writes text to a terminal and JSON anywhere else.
	FormatAuto Format = "auto"
	// FormatJSON writes one JSON object per line.
	FormatJSON Format = "json"
	// FormatText writes human-readable lines, styled on a terminal.
	FormatText Format = "text"
)

func (f Format) String() string {
	return string(f)
}

// Set sets the format from its name, as flag.Value requires.
func (f *Format) Set(name string) error {
	format := Format(name)
	if _, err := format.formatter(io.Discard); err != nil {
		return err
	}
	*f = format
	return nil
}

// formatter returns the Charm formatter that writes in f to w.
func (f Format) formatter(w io.Writer) (log.Formatter, error) {
	switch f {
	case FormatJSON:
		return log.JSONFormatter, nil
	case FormatText:
		return log.TextFormatter, nil
	case FormatAuto:
		if isTerminal(w) {
			return log.TextFormatter, nil
		}
		return log.JSONFormatter, nil
	default:
		return 0, fmt.Errorf("invalid log format %q: want %s, %s or %s", string(f), FormatAuto, FormatJSON, FormatText)
	}
}

// Level is the lowest level a logger writes: debug, info, warn or error. It
// is a flag.Value.
type Level string

// The levels a logger can write from.
const (
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
)

func (l Level) String() string {
	return string(l)
}

// Set sets the level from its name, as flag.Value requires.
func (l *Level) Set(name string) error {
	level := Level(name)
	if _, err := level.charmLevel(); err != nil {
		return err
	}
	*l = level
	return nil
}

// charmLevel returns the Charm level of l.
func (l Level) charmLevel() (log.Level, error) {
	switch l {
	case LevelDebug:
		return log.DebugLevel, nil
	case LevelInfo:
		return log.InfoLevel, nil
	case LevelWarn:
		return log.WarnLevel, nil
	case LevelError:
		return log.ErrorLevel, nil
	default:
		return 0, fmt.Errorf("invalid log level %q: want %s, %s, %s or %s", string(l), LevelDebug, LevelInfo, LevelWarn, LevelError)
	}
}

// New returns a logger that writes to w in the given format, from the given
// level up.
func New(w io.Writer, format Format, level Level) (logr.Logger, error) {
	lvl, err := level.charmLevel()
	if err != nil {
		return logr.Discard(), err
	}
	formatter, err := format.formatter(w)
	if err != nil {
		return logr.Discard(), err
	}
	handler := log.NewWithOptions(w, log.Options{
		Level:           lvl,
		Formatter:       formatter,
		ReportTimestamp: true,
		TimeFormat:      time.RFC3339,
	})
	return logr.FromSlogHandler(verboseAsDebug{handler}), nil
}

// verboseAsDebug treats every logr verbosity level as debug. logr maps V(n)
// to the slog level -n, and Charm's log only names the levels it knows, so
// V(1) to V(3) would have no level, and V(5) and up would never show.
type verboseAsDebug struct {
	slog.Handler
}

func (h verboseAsDebug) Enabled(ctx context.Context, level slog.Level) bool {
	return h.Handler.Enabled(ctx, asDebug(level))
}

func (h verboseAsDebug) Handle(ctx context.Context, record slog.Record) error {
	record.Level = asDebug(record.Level)
	return h.Handler.Handle(ctx, record)
}

func (h verboseAsDebug) WithAttrs(attrs []slog.Attr) slog.Handler {
	return verboseAsDebug{h.Handler.WithAttrs(attrs)}
}

func (h verboseAsDebug) WithGroup(name string) slog.Handler {
	return verboseAsDebug{h.Handler.WithGroup(name)}
}

func asDebug(level slog.Level) slog.Level {
	if level < slog.LevelInfo {
		return slog.LevelDebug
	}
	return level
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
