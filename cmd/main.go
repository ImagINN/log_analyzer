package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/ImagINN/log_analyzer/internal/color"
	"github.com/ImagINN/log_analyzer/internal/filter"
	"github.com/ImagINN/log_analyzer/internal/output"
	"github.com/ImagINN/log_analyzer/internal/parser"
	"github.com/ImagINN/log_analyzer/internal/stats"
)

const version = "0.2.0"

const usage = `log_analyzer - A simple log file analyzer

Usage:
  log_analyzer [flags]

Flags:
  -file     string   Log file path; repeat for multiple files (omit or use - for stdin)
  -level    string   Filter by log level: DEBUG, INFO, WARN, ERROR, FATAL
  -keyword  string   Filter lines containing this keyword (case-insensitive, substring)
  -regex    string   Filter lines matching this regular expression
  -from     string   Start time filter (format: "2006-01-02 15:04:05")
  -to       string   End time filter   (format: "2006-01-02 15:04:05")
  -format   string   Output format: text (default), json, csv
  -color    bool     Colorize output (default: auto-detect terminal)
  -no-color          Disable colorized output
  -stats             Show statistics summary after output
  -version           Show version

Examples:
  log_analyzer -file app.log
  log_analyzer -file app.log -level ERROR -format json
  log_analyzer -file a.log -file b.log -stats
  log_analyzer -file app.log -regex "timeout|connection refused"
  log_analyzer -file app.log -from "2024-01-15 08:00:00" -to "2024-01-15 18:00:00"
  cat app.log | log_analyzer -level WARN -format csv
`

// multiFlag allows -file to be specified multiple times.
type multiFlag []string

func (m *multiFlag) String() string {
	if m == nil {
		return ""
	}
	return fmt.Sprintf("%v", []string(*m))
}

func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

func main() {
	var files multiFlag

	flag.Var(&files, "file", "Log file path (repeat for multiple files; use - for stdin)")

	var (
		level       = flag.String("level", "", "Filter by log level")
		keyword     = flag.String("keyword", "", "Filter by keyword (substring)")
		regexPat    = flag.String("regex", "", "Filter by regex pattern")
		fromStr     = flag.String("from", "", `Start time filter (format: "2006-01-02 15:04:05")`)
		toStr       = flag.String("to", "", `End time filter (format: "2006-01-02 15:04:05")`)
		formatStr   = flag.String("format", "text", "Output format: text, json, csv")
		forceColor  = flag.Bool("color", false, "Force colorized output")
		noColor     = flag.Bool("no-color", false, "Disable colorized output")
		showStats   = flag.Bool("stats", false, "Show statistics summary")
		showVersion = flag.Bool("version", false, "Show version")
	)

	flag.Usage = func() { fmt.Print(usage) }
	flag.Parse()

	if *showVersion {
		fmt.Printf("log_analyzer v%s\n", version)
		return
	}

	// Determine output format
	format, err := output.ParseFormat(*formatStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Color: auto-detect terminal unless forced/disabled
	colorEnabled := color.IsTerminal(os.Stdout)
	if *forceColor {
		colorEnabled = true
	}
	if *noColor {
		colorEnabled = false
	}
	// JSON and CSV output should never be colorized
	if format != output.FormatText {
		colorEnabled = false
	}

	from, to, err := parseTimeFlags(*fromStr, *toStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Default to stdin when no file is given
	if len(files) == 0 {
		files = append(files, "-")
	}

	entries, err := parser.ParseFiles([]string(files))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading log: %v\n", err)
		os.Exit(1)
	}

	filtered, err := filter.Apply(entries, filter.Options{
		Level:   *level,
		Keyword: *keyword,
		Regex:   *regexPat,
		From:    from,
		To:      to,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if colorEnabled {
		for _, e := range filtered {
			fmt.Println(color.Colorize(e, true))
		}
	} else {
		if err := output.Write(os.Stdout, filtered, format); err != nil {
			fmt.Fprintf(os.Stderr, "error writing output: %v\n", err)
			os.Exit(1)
		}
	}

	if *showStats {
		if format == output.FormatText {
			fmt.Println()
		}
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
