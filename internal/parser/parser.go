package parser

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
)

type LogLevel string

const (
	DEBUG LogLevel = "DEBUG"
	INFO  LogLevel = "INFO"
	WARN  LogLevel = "WARN"
	ERROR LogLevel = "ERROR"
	FATAL LogLevel = "FATAL"
)

type LogEntry struct {
	Timestamp time.Time
	Level     LogLevel
	Message   string
	Raw       string
}

var (
	// Supported log patterns
	logPatterns = []*regexp.Regexp{
		// 2024-01-15 10:30:45 ERROR message
		regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2})\s+(DEBUG|INFO|WARN|WARNING|ERROR|FATAL)\s+(.+)$`),
		// 2024-01-15T10:30:45 ERROR message
		regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})\s+(DEBUG|INFO|WARN|WARNING|ERROR|FATAL)\s+(.+)$`),
		// [2024-01-15 10:30:45] [ERROR] message
		regexp.MustCompile(`^\[(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2})\]\s+\[(DEBUG|INFO|WARN|WARNING|ERROR|FATAL)\]\s+(.+)$`),
		// 2024-01-15T10:30:45Z ERROR message (UTC suffix)
		regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z?)\s+(DEBUG|INFO|WARN|WARNING|ERROR|FATAL)\s+(.+)$`),
	}

	timeFormats = []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z",
	}
)

// ParseLine parses a single log line into a LogEntry.
// Returns the entry and a non-nil error if the format is unrecognized.
func ParseLine(line string) (*LogEntry, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, fmt.Errorf("empty line")
	}

	for _, pattern := range logPatterns {
		matches := pattern.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		var t time.Time
		for _, format := range timeFormats {
			parsed, err := time.Parse(format, matches[1])
			if err == nil {
				t = parsed
				break
			}
		}

		level := LogLevel(strings.ToUpper(matches[2]))
		if level == "WARNING" {
			level = WARN
		}

		return &LogEntry{
			Timestamp: t,
			Level:     level,
			Message:   matches[3],
			Raw:       line,
		}, nil
	}

	// Return entry with raw text even for unrecognized formats
	return &LogEntry{Raw: line}, fmt.Errorf("unrecognized log format")
}

// ParseFile reads and parses all log entries from a file.
// Use path="" or path="-" to read from stdin.
func ParseFile(path string) ([]*LogEntry, error) {
	var reader io.Reader

	if path == "" || path == "-" {
		reader = os.Stdin
	} else {
		f, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("cannot open file: %w", err)
		}
		defer f.Close()
		reader = f
	}

	return ParseReader(reader)
}

// ParseFiles reads and parses log entries from multiple files, merging results.
// Stdin ("-" or "") is included at most once even if listed multiple times.
func ParseFiles(paths []string) ([]*LogEntry, error) {
	var all []*LogEntry
	stdinRead := false

	for _, path := range paths {
		isStdin := path == "" || path == "-"
		if isStdin {
			if stdinRead {
				continue
			}
			stdinRead = true
		}

		entries, err := ParseFile(path)
		if err != nil {
			return nil, err
		}
		all = append(all, entries...)
	}

	return all, nil
}

// ParseReader reads and parses all log entries from an io.Reader.
func ParseReader(r io.Reader) ([]*LogEntry, error) {
	var entries []*LogEntry

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		entry, _ := ParseLine(line)
		if entry != nil {
			entries = append(entries, entry)
		}
	}

	return entries, scanner.Err()
}
