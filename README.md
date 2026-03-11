# log_analyzer

A fast and simple command-line log file analyzer written in Go.

## Features

- Read from a file or stdin
- Filter by log level (`DEBUG`, `INFO`, `WARN`, `ERROR`, `FATAL`)
- Filter by keyword (case-insensitive)
- Filter by date/time range
- Statistics summary

## Supported Log Formats

```
2024-01-15 10:30:45 ERROR Something went wrong
2024-01-15T10:30:45 INFO  Server started on :8080
[2024-01-15 10:30:45] [WARN] Disk usage above 80%
```

## Installation

```bash
git clone https://github.com/ImagINN/log_analyzer.git
cd log_analyzer
go build -o log_analyzer ./cmd
```

## Usage

```bash
# Analyze a file
log_analyzer -file app.log

# Filter by level
log_analyzer -file app.log -level ERROR

# Search by keyword and show stats
log_analyzer -file app.log -keyword "timeout" -stats

# Filter by time range
log_analyzer -file app.log -from "2024-01-15 08:00:00" -to "2024-01-15 18:00:00"

# Pipe from stdin
cat app.log | log_analyzer -level WARN -stats
```

## Flags

| Flag       | Description                                        |
|------------|----------------------------------------------------|
| `-file`    | Log file path (omit or use `-` for stdin)          |
| `-level`   | Filter by log level: DEBUG, INFO, WARN, ERROR, FATAL |
| `-keyword` | Case-insensitive keyword filter                    |
| `-from`    | Start time: `"2006-01-02 15:04:05"`               |
| `-to`      | End time: `"2006-01-02 15:04:05"`                 |
| `-stats`   | Print statistics summary                           |
| `-version` | Print version                                      |

## License

MIT
