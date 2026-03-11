package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ImagINN/log_analyzer/internal/filter"
	"github.com/ImagINN/log_analyzer/internal/parser"
	"github.com/ImagINN/log_analyzer/internal/stats"
)

const version = "0.1.0"

const usage = `log_analyzer - A simple log file analyzer

Usage:
  log_analyzer [flags]

Flags:
  -file     string   Log file path (omit or use - for stdin)
  -level    string   Filter by log level: DEBUG, INFO, WARN, ERROR, FATAL
  -keyword  string   Filter lines containing this keyword (case-insensitive)
  -from     string   Start time filter (format: "2006-01-02 15:04:05")
  -to       string   End time filter   (format: "2006-01-02 15:04:05")
  -stats             Show statistics summary after output
  -version           Show version

Examples:
  log_analyzer -file app.log
  log_analyzer -file app.log -level ERROR
  log_analyzer -file app.log -keyword "timeout" -stats
  log_analyzer -file app.log -from "2024-01-15 08:00:00" -to "2024-01-15 18:00:00"
  cat app.log | log_analyzer -level WARN -stats
`

func main() {
	var (
		filePath    = flag.String("file", "", "Log file path (use - for stdin)")
		level       = flag.String("level", "", "Filter by log level")
		keyword     = flag.String("keyword", "", "Filter by keyword")
		fromStr     = flag.String("from", "", `Start time filter (format: "2006-01-02 15:04:05")`)
		toStr       = flag.String("to", "", `End time filter (format: "2006-01-02 15:04:05")`)
		showStats   = flag.Bool("stats", false, "Show statistics summary")
		showVersion = flag.Bool("version", false, "Show version")
	)

	flag.Usage = func() { fmt.Print(usage) }
	flag.Parse()

	if *showVersion {
		fmt.Printf("log_analyzer v%s\n", version)
		return
	}

	from, to, err := parseTimeFlags(*fromStr, *toStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	entries, err := parser.ParseFile(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading log: %v\n", err)
		os.Exit(1)
	}

	filtered := filter.Apply(entries, filter.Options{
		Level:   *level,
		Keyword: *keyword,
		From:    from,
		To:      to,
	})

	for _, e := range filtered {
		fmt.Println(e.Raw)
	}

	if *showStats {
		fmt.Println()
		s := stats.Calculate(filtered)
		s.Print()
	}
}

func parseTimeFlags(fromStr, toStr string) (from, to time.Time, err error) {
	const layout = "2006-01-02 15:04:05"

	if fromStr != "" {
		from, err = time.Parse(layout, fromStr)
		if err != nil {
			return from, to, fmt.Errorf("invalid -from value %q: expected format \"2006-01-02 15:04:05\"", fromStr)
		}
	}

	if toStr != "" {
		to, err = time.Parse(layout, toStr)
		if err != nil {
			return from, to, fmt.Errorf("invalid -to value %q: expected format \"2006-01-02 15:04:05\"", toStr)
		}
	}

	return from, to, nil
}
