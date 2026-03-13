package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/ImagINN/log_analyzer/internal/parser"
)

// Format represents the output format type.
type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
	FormatCSV  Format = "csv"
)

// ParseFormat returns a Format from string, error if unknown.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(s) {
	case "", "text":
		return FormatText, nil
	case "json":
		return FormatJSON, nil
	case "csv":
		return FormatCSV, nil
	default:
		return "", fmt.Errorf("unknown format %q: use text, json, or csv", s)
	}
}

// Write outputs entries in the given format to w.
func Write(w io.Writer, entries []*parser.LogEntry, format Format) error {
	switch format {
	case FormatJSON:
		return writeJSON(w, entries)
	case FormatCSV:
		return writeCSV(w, entries)
	default:
		return writeText(w, entries)
	}
}

func writeText(w io.Writer, entries []*parser.LogEntry) error {
	for _, e := range entries {
		if _, err := fmt.Fprintln(w, e.Raw); err != nil {
			return err
		}
	}
	return nil
}

type jsonEntry struct {
	Timestamp string `json:"timestamp,omitempty"`
	Level     string `json:"level,omitempty"`
	Message   string `json:"message,omitempty"`
	Raw       string `json:"raw"`
}

func writeJSON(w io.Writer, entries []*parser.LogEntry) error {
	out := make([]jsonEntry, len(entries))
	for i, e := range entries {
		je := jsonEntry{Raw: e.Raw}
		if !e.Timestamp.IsZero() {
			je.Timestamp = e.Timestamp.Format("2006-01-02T15:04:05")
		}
		if e.Level != "" {
			je.Level = string(e.Level)
		}
		if e.Message != "" {
			je.Message = e.Message
		}
		out[i] = je
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func writeCSV(w io.Writer, entries []*parser.LogEntry) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"timestamp", "level", "message", "raw"}); err != nil {
		return err
	}
	for _, e := range entries {
		ts := ""
		if !e.Timestamp.IsZero() {
			ts = e.Timestamp.Format("2006-01-02T15:04:05")
		}
		if err := cw.Write([]string{ts, string(e.Level), e.Message, e.Raw}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
