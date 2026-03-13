<div align="center">

```
██╗      ██████╗  ██████╗      █████╗ ███╗   ██╗ █████╗ ██╗  ██╗   ██╗███████╗███████╗██████╗
██║     ██╔═══██╗██╔════╝     ██╔══██╗████╗  ██║██╔══██╗██║  ╚██╗ ██╔╝╚══███╔╝██╔════╝██╔══██╗
██║     ██║   ██║██║  ███╗    ███████║██╔██╗ ██║███████║██║   ╚████╔╝   ███╔╝ █████╗  ██████╔╝
██║     ██║   ██║██║   ██║    ██╔══██║██║╚██╗██║██╔══██║██║    ╚██╔╝   ███╔╝  ██╔══╝  ██╔══██╗
███████╗╚██████╔╝╚██████╔╝    ██║  ██║██║ ╚████║██║  ██║███████╗██║   ███████╗███████╗██║  ██║
╚══════╝ ╚═════╝  ╚═════╝     ╚═╝  ╚═╝╚═╝  ╚═══╝╚═╝  ╚═╝╚══════╝╚═╝   ╚══════╝╚══════╝╚═╝  ╚═╝
```

**A fast, lightweight CLI log file analyzer written in Go.**

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![Version](https://img.shields.io/badge/version-0.2.0-blue?style=flat)](#)
[![License](https://img.shields.io/badge/license-MIT-green?style=flat)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey?style=flat)](#)

</div>

---

## 📖 What is log_analyzer?

`log_analyzer` is an open-source command-line tool that helps you quickly slice, filter, and analyze log files — without any setup, config files, or external dependencies. Just build and run.

Whether you're debugging a production incident, scanning for patterns across multiple service logs, or exporting structured data to a pipeline, `log_analyzer` stays out of your way and gets the job done.

---

## ✨ Features

| Feature | Description |
|---|---|
| 🔍 **Level filtering** | Instantly narrow down to `DEBUG`, `INFO`, `WARN`, `ERROR`, or `FATAL` |
| 🔎 **Keyword search** | Case-insensitive substring matching across all log lines |
| 🧪 **Regex filtering** | Full regular expression support — `timeout\|refused`, `(?i)error.*db`, etc. |
| 📅 **Time range** | Slice logs between any two timestamps |
| 📂 **Multi-file** | Merge and analyze multiple log files in a single pass |
| 📊 **Statistics** | Per-level breakdown summary at a glance |
| 🎨 **Color output** | Auto-detected ANSI colors in terminal; suppressed in pipes/files |
| 📄 **Output formats** | Export as `text` (default), `json`, or `csv` |
| ⚡ **Zero dependencies** | Pure Go stdlib — no external packages required |
| 🔁 **stdin support** | Pipe-friendly: `cat app.log \| log_analyzer -level ERROR` |

---

## 🚀 Installation

### Prerequisites

- [Go 1.22+](https://golang.org/dl/)

### Build from source

```bash
git clone https://github.com/ImagINN/log_analyzer.git
cd log_analyzer
go build -o log_analyzer ./cmd
```

### (Optional) Install globally

```bash
sudo cp ./log_analyzer /usr/local/bin/log_analyzer
```

---

## 📦 Project Structure

```
log_analyzer/
├── cmd/
│   └── main.go              # Entry point, flag parsing
├── internal/
│   ├── parser/
│   │   └── parser.go        # Log line parsing, multi-file reading
│   ├── filter/
│   │   └── filter.go        # Level, keyword, regex, time-range filtering
│   ├── output/
│   │   └── output.go        # text / JSON / CSV writers
│   ├── stats/
│   │   └── stats.go         # Per-level statistics
│   └── color/
│       └── color.go         # ANSI terminal colorization
├── testdata/
│   └── sample.log           # Example log file for testing
└── README.md
```

---

## 📋 Supported Log Formats

`log_analyzer` auto-detects the following timestamp and level patterns:

```
2024-01-15 10:30:45 ERROR  Something went wrong
2024-01-15T10:30:45 INFO   Server started on :8080
[2024-01-15 10:30:45] [WARN] Disk usage above 80%
2024-01-15T10:30:45Z FATAL  Out of memory
```

> Lines with unrecognized formats are included as raw text and pass through all time filters.

---

## 🛠️ Usage

```
log_analyzer [flags]
```

### Flags

| Flag | Type | Description |
|---|---|---|
| `-file` | `string` | Log file path — **repeatable** for multiple files (omit or use `-` for stdin) |
| `-level` | `string` | Filter by level: `DEBUG` `INFO` `WARN` `ERROR` `FATAL` |
| `-keyword` | `string` | Substring keyword filter (case-insensitive) |
| `-regex` | `string` | Regular expression filter |
| `-from` | `string` | Start time: `"2006-01-02 15:04:05"` |
| `-to` | `string` | End time: `"2006-01-02 15:04:05"` |
| `-format` | `string` | Output format: `text` (default), `json`, `csv` |
| `-color` | `bool` | Force color output |
| `-no-color` | `bool` | Disable color output |
| `-stats` | `bool` | Print level statistics after output |
| `-version` | `bool` | Print version and exit |

---

## 💡 Examples

### Basic filtering

```bash
# Show only errors
log_analyzer -file app.log -level ERROR

# Search for a keyword
log_analyzer -file app.log -keyword "timeout" -stats

# Filter by time range
log_analyzer -file app.log \
  -from "2024-01-15 09:00:00" \
  -to "2024-01-15 17:00:00"
```

### Regex patterns

```bash
# Match multiple patterns
log_analyzer -file app.log -regex "timeout|refused|unreachable"

# Case-insensitive regex
log_analyzer -file app.log -regex "(?i)failed.*connection"

# Combine with level filter
log_analyzer -file app.log -level ERROR -regex "database|redis"
```

### Multiple files

```bash
# Merge two service logs
log_analyzer -file api.log -file worker.log -stats

# Merge and export as JSON
log_analyzer -file api.log -file worker.log -format json > combined.json
```

### Output formats

```bash
# Export to JSON
log_analyzer -file app.log -level ERROR -format json

# Export to CSV
log_analyzer -file app.log -format csv > report.csv

# Pipe CSV into another tool
log_analyzer -file app.log -format csv | cut -d',' -f1,2
```

### Color output

```bash
# Auto-detected in terminal (no flag needed)
log_analyzer -file app.log

# Force colors (e.g. in scripts that support ANSI)
log_analyzer -file app.log -color

# Disable colors explicitly
log_analyzer -file app.log -no-color
```

### Stdin / pipes

```bash
# Pipe from another command
cat app.log | log_analyzer -level WARN -stats

# Use with tail for live-like filtering
tail -n 100 app.log | log_analyzer -regex "ERROR|FATAL"
```

---

## 🎨 Color Reference

When output is a terminal, log lines are colorized by level:

| Level | Color |
|---|---|
| `FATAL` | **Bold Red** |
| `ERROR` | Red |
| `WARN` | Yellow |
| `INFO` | Cyan |
| `DEBUG` | Gray |

> Colors are automatically disabled when writing to files, pipes, or non-TTY outputs.

---

## 📊 Statistics Output Example

```
──────────────────────────────
  Total:       25
──────────────────────────────
  FATAL:       1
  ERROR:       5
  WARN:        5
  INFO:        10
  DEBUG:       4
──────────────────────────────
```

---

## 🤝 Contributing

Contributions are welcome! Here's how to get started:

1. **Fork** the repository
2. **Create** a feature branch: `git checkout -b feature/my-feature`
3. **Commit** your changes: `git commit -m "Add my feature"`
4. **Push** to your branch: `git push origin feature/my-feature`
5. **Open** a Pull Request

Please keep code changes focused, add comments for non-obvious logic, and test your changes against `testdata/sample.log` before submitting.

---

## 📄 License

This project is licensed under the **MIT License** — see the [LICENSE](LICENSE) file for details.

---

<div align="center">

Made with ❤️ in Go · [Report a Bug](https://github.com/ImagINN/log_analyzer/issues) · [Request a Feature](https://github.com/ImagINN/log_analyzer/issues)

</div>
