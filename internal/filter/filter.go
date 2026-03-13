package filter

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ImagINN/log_analyzer/internal/parser"
)

// Options holds the filtering criteria.
type Options struct {
	Level   string    // Filter by log level (case-insensitive)
	Keyword string    // Filter by keyword in raw log line (substring, case-insensitive)
	Regex   string    // Filter by regex pattern in raw log line
	From    time.Time // Include entries at or after this time
	To      time.Time // Include entries at or before this time
}

// Apply filters log entries based on the given options.
// Returns an error if the Regex pattern is invalid.
func Apply(entries []*parser.LogEntry, opts Options) ([]*parser.LogEntry, error) {
	var re *regexp.Regexp
	if opts.Regex != "" {
		var err error
		re, err = regexp.Compile(opts.Regex)
		if err != nil {
			return nil, fmt.Errorf("invalid -regex pattern: %w", err)
		}
	}

	result := make([]*parser.LogEntry, 0, len(entries))
	for _, e := range entries {
		if !matchLevel(e, opts.Level) {
			continue
		}
		if !matchKeyword(e, opts.Keyword) {
			continue
		}
		if !matchRegex(e, re) {
			continue
		}
		if !matchTimeRange(e, opts.From, opts.To) {
			continue
		}
		result = append(result, e)
	}

	return result, nil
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

func matchRegex(e *parser.LogEntry, re *regexp.Regexp) bool {
	if re == nil {
		return true
	}
	return re.MatchString(e.Raw)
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
