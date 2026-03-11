package stats

import (
	"fmt"
	"strings"

	"github.com/ImagINN/log_analyzer/internal/parser"
)

// Summary holds aggregate statistics for a set of log entries.
type Summary struct {
	Total   int
	ByLevel map[parser.LogLevel]int
	Unknown int // lines with no recognized level
}

// Calculate computes statistics from a slice of log entries.
func Calculate(entries []*parser.LogEntry) Summary {
	s := Summary{
		Total:   len(entries),
		ByLevel: make(map[parser.LogLevel]int),
	}

	for _, e := range entries {
		if e.Level != "" {
			s.ByLevel[e.Level]++
		} else {
			s.Unknown++
		}
	}

	return s
}

// Print writes a formatted summary table to stdout.
func (s Summary) Print() {
	sep := strings.Repeat("─", 30)
	fmt.Println(sep)
	fmt.Printf("  %-12s %d\n", "Total:", s.Total)
	fmt.Println(sep)

	orderedLevels := []parser.LogLevel{
		parser.FATAL,
		parser.ERROR,
		parser.WARN,
		parser.INFO,
		parser.DEBUG,
	}

	for _, l := range orderedLevels {
		if count, ok := s.ByLevel[l]; ok && count > 0 {
			fmt.Printf("  %-12s %d\n", string(l)+":", count)
		}
	}

	if s.Unknown > 0 {
		fmt.Printf("  %-12s %d\n", "UNKNOWN:", s.Unknown)
	}

	fmt.Println(sep)
}
