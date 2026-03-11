package filter

import (
	"strings"
	"time"

	"github.com/ImagINN/log_analyzer/internal/parser"
)

// Options holds the filtering criteria.
type Options struct {
	Level   string    // Filter by log level (case-insensitive)
	Keyword string    // Filter by keyword in raw log line
	From    time.Time // Include entries at or after this time
	To      time.Time // Include entries at or before this time
}

// Apply filters log entries based on the given options.
func Apply(entries []*parser.LogEntry, opts Options) []*parser.LogEntry {
	result := make([]*parser.LogEntry, 0, len(entries))

	for _, e := range entries {
		if !matchLevel(e, opts.Level) {
			continue
		}
		if !matchKeyword(e, opts.Keyword) {
			continue
		}
		if !matchTimeRange(e, opts.From, opts.To) {
			continue
		}
		result = append(result, e)
	}

	return result
}

func matchLevel(e *parser.LogEntry, level string) bool {
	if level == "" {
		return true
	}
	return strings.EqualFold(string(e.Level), level)
}

func matchKeyword(e *parser.LogEntry, keyword string) bool {
	if keyword == "" {
		return true
	}
	return strings.Contains(strings.ToLower(e.Raw), strings.ToLower(keyword))
}

func matchTimeRange(e *parser.LogEntry, from, to time.Time) bool {
	// Lines with no parseable timestamp pass through time filters
	if e.Timestamp.IsZero() {
		return true
	}
	if !from.IsZero() && e.Timestamp.Before(from) {
		return false
	}
	if !to.IsZero() && e.Timestamp.After(to) {
		return false
	}
	return true
}
