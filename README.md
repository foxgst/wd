# wd

A comprehensive command line tool for various file system operations.

## Features

- **file-search / fs** - Powerful file search with filtering, sorting, and multiple output formats

## Installation

### Build from source

```bash
# Clone the repository
git clone <repository-url>
cd wd

# Build wd
go build -o wd.exe ./cmd/wd

# Build file-search (standalone version)
cd file-search
go build -o file-search.exe ./cmd/file-search
```

## Usage

### wd CLI

```bash
# Show help
wd --help

# Search for files using fs command
wd fs [flags]

# Or use file-search command (they are aliases)
wd file-search [flags]
```

### file-search standalone

```bash
# Show help
./file-search --help

# Search for files
./file-search [flags]
```

## Command Line Options

| Flag | Shorthand | Description | Default |
|------|-----------|-------------|---------|
| `--dir` | `-d` | Search directories (can be specified multiple times) | Current directory |
| `--include-ext` | `-e` | File extensions to include (can be multiple or comma-separated) | - |
| `--exclude-ext` | `-E` | File extensions to exclude (can be multiple or comma-separated) | - |
| `--include-name` | `-n` | Filename keywords to include (can be multiple or comma-separated) | - |
| `--exclude-name` | `-N` | Filename keywords to exclude (can be multiple or comma-separated) | - |
| `--match-name` | `-m` | Filename keywords to match any (can be multiple or comma-separated) | - |
| `--min-size` | `-s` | Minimum file size (e.g. 1KB, 1MB) | - |
| `--max-size` | `-S` | Maximum file size | - |
| `--modified-after` | `-a` | Filter files modified after this date (format: YYYY-MM-DD or YYYY-MM-DD HH:MM:SS) | - |
| `--modified-before` | `-b` | Filter files modified before this date (format: YYYY-MM-DD or YYYY-MM-DD HH:MM:SS) | - |
| `--modified-within` | `-w` | Only include files modified within recent duration (e.g. `5m` = 5 minutes, `2h` = 2 hours, `1d` = 1 day) | - |
| `--output-fields` | `-o` | Output fields (brief, standard, full, or comma-separated) | `path` |
| `--sort` | `-r` | Sort option (path, name, size, modified, created) with `:asc` or `:desc` | `path:asc` |
| `--format` | `-f` | Display format (table, list, tree, json, yaml, csv, tsv) | `table` |
| `--summary` | `-u` | Show search results summary | `false` |
| `--print-elapsed-time` |  | Show program runtime duration | `false` |
| `--print-unique-dir` | | Print unique directories only once in table formats | `true` |
| `--hash-alg` | | Hash algorithm (md5, sha-1, sha-256, sha-512, crc32) | `sha-256` |
| `--hash-width` | | Hash display width (0 for full hash) | `8` |
| `--name-width` | | Maximum filename display width (0 for no truncation) | `0` |
| `--colourful` | | Enable colored output for better readability | `false` |

## Output Fields

- `brief` - `[name]`
- `standard` - `[name, size]`
- `full` - `[name, created, modified, size, path]`
- Custom - Comma-separated list of fields: `name,path,size,modified,hash`

## Output Formats

- **table** - Human-readable table format
- **list** - Simple one-path-per-line format
- **tree** - Tree view showing directory structure
- **json** - JSON format for programmatic processing
- **yaml** - YAML format
- **csv** - CSV format for spreadsheets
- **tsv** - Tab-separated values

## Examples

### Find all Go files in current directory

```bash
wd fs -d . -e go -o "name,path" -f list
```

### Find all PDF files larger than 1MB in Documents

```bash
wd fs -d ~/Documents -e pdf -s 1MB -u -t
```

### Find all Go files modified after 2024-01-01

```bash
wd fs -d . -e go -a 2024-01-01
```

### Find files modified between two dates

```bash
wd fs -d . -a 2024-01-01 -b 2024-02-01 -u
```

### Find files modified in the last 2 hours

```bash
wd fs -d . -w 2h
```

### Find files modified in the last day

```bash
wd fs -d . -w 1d -u -t
```

 ### Search for files containing "readme" in name, output as JSON

```bash
wd fs -n readme -f json
```

### Search with multiple include extensions

```bash
wd fs -e go,mod,sum -o name -f table
```

## Project Structure

```
wd/
├── cmd/
│   └── wd/              # wd CLI entry point
├── pkg/
│   └── file-search/     # wd integration for file search
├── file-search/         # Standalone file-search module
│   ├── cmd/file-search/ # Standalone entry point
│   └── pkg/
│       ├── command/     # Shared command implementation
│       ├── filter/       # File filtering logic
│       ├── formatter/   # Output formatting
│       ├── scanner/      # File system scanning
│       ├── sorter/       # Sorting implementation
│       └── summary/      # Summary generation
└── README.md
```

## License

MIT
