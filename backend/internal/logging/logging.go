// Package logging builds the logger the server writes its log entries with.
package logging

import (
	"fmt"
	"io"
	"log/slog"
)

// Format is how a log entry is written.
type Format int

const (
	// JSON writes one JSON object per line, which Cloud Logging and other log services read.
	JSON Format = iota

	// Text writes one line of key=value pairs, which is easier to read in a terminal.
	Text
)

// ParseFormat reads the LOG_FORMAT setting. An empty value means JSON.
func ParseFormat(raw string) (Format, error) {
	switch raw {
	case "", "json":
		return JSON, nil
	case "text":
		return Text, nil
	}

	return JSON, fmt.Errorf("LOG_FORMAT is %q: it must be json or text", raw)
}

// New returns a logger that writes the entries at or above level to w.
func New(w io.Writer, level slog.Level, format Format) *slog.Logger {
	options := &slog.HandlerOptions{Level: level}

	if format == Text {
		return slog.New(slog.NewTextHandler(w, options))
	}

	options.ReplaceAttr = cloudLoggingNames

	return slog.New(slog.NewJSONHandler(w, options))
}

// cloudLoggingNames renames the level and message keys to the ones Cloud Logging reads, so an
// entry shows with the right severity there. The standard names are level, msg and WARN.
func cloudLoggingNames(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return attr
	}

	switch attr.Key {
	case slog.MessageKey:
		attr.Key = "message"
	case slog.LevelKey:
		attr.Key = "severity"

		level, ok := attr.Value.Any().(slog.Level)
		if ok && level >= slog.LevelWarn && level < slog.LevelError {
			attr.Value = slog.StringValue("WARNING")
		}
	}

	return attr
}
