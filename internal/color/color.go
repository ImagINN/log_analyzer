// Package color provides ANSI terminal colorization for log output.
// Colors are automatically disabled when output is not a terminal (pipes, files).
package color

import (
	"io"
	"os"

	"github.com/ImagINN/log_analyzer/internal/parser"
)

const (
	reset  = "\033[0m"
	red    = "\033[31m"
	yellow = "\033[33m"
	cyan   = "\033[36m"
	white  = "\033[37m"
	gray   = "\033[90m"
	bold   = "\033[1m"
)

// IsTerminal reports whether w is a terminal (supports ANSI colors).
func IsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	// ModeCharDevice is set for terminals but not for pipes/files.
	return fi.Mode()&os.ModeCharDevice != 0
}

// Colorize wraps a log line in ANSI color codes based on its level.
// Returns the raw line unchanged if colors are not enabled.
func Colorize(entry *parser.LogEntry, enabled bool) string {
	if !enabled {
		return entry.Raw
	}

	switch entry.Level {
	case parser.FATAL:
		return bold + red + entry.Raw + reset
	case parser.ERROR:
		return red + entry.Raw + reset
	case parser.WARN:
		return yellow + entry.Raw + reset
	case parser.INFO:
		return cyan + entry.Raw + reset
	case parser.DEBUG:
		return gray + entry.Raw + reset
	default:
		return white + entry.Raw + reset
	}
}
