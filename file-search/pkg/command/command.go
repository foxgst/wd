package command

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/foxgst/wd/file-search/pkg/filter"
	"github.com/foxgst/wd/file-search/pkg/formatter"
	"github.com/foxgst/wd/file-search/pkg/scanner"
	"github.com/foxgst/wd/file-search/pkg/sorter"
	"github.com/foxgst/wd/file-search/pkg/summary"
	"github.com/spf13/cobra"
)

var (
	Dirs            []string
	IncludeExt      []string
	ExcludeExt      []string
	IncludeName     []string
	ExcludeName     []string
	MatchName       []string
	MinSize         string
	MaxSize         string
	ModifiedAfter   string
	ModifiedBefore  string
	ModifiedWithin  string
	OutputFields    string
	SortOption      string
	DisplayFormat   string
	ShowSummary     bool
	ShowElapsedTime bool
	PrintUniqueDir  bool
	HashAlg         string
	HashWidth       int
	NameWidth       int
	Colourful       bool
)

// SetupFlags configures all the command line flags for file search
func SetupFlags(cmd *cobra.Command) {
	cmd.PersistentFlags().StringSliceVarP(&Dirs, "dir", "d", []string{}, "Search directories (can be specified multiple times)")
	cmd.PersistentFlags().StringSliceVarP(&IncludeExt, "include-ext", "e", []string{}, "File extensions to include (can be specified multiple times or comma-separated)")
	cmd.PersistentFlags().StringSliceVarP(&ExcludeExt, "exclude-ext", "E", []string{}, "File extensions to exclude (can be specified multiple times or comma-separated)")
	cmd.PersistentFlags().StringSliceVarP(&IncludeName, "include-name", "n", []string{}, "Filename keywords to include (can be specified multiple times or comma-separated)")
	cmd.PersistentFlags().StringSliceVarP(&ExcludeName, "exclude-name", "N", []string{}, "Filename keywords to exclude (can be specified multiple times or comma-separated)")
	cmd.PersistentFlags().StringSliceVarP(&MatchName, "match-name", "m", []string{}, "Filename keywords to match any (can be specified multiple times or comma-separated)")
	cmd.PersistentFlags().StringVarP(&MinSize, "min-size", "s", "", "Minimum file size")
	cmd.PersistentFlags().StringVarP(&MaxSize, "max-size", "S", "", "Maximum file size")
	cmd.PersistentFlags().StringVarP(&ModifiedAfter, "modified-after", "a", "", "Modified after this date (format: YYYY-MM-DD or YYYY-MM-DD HH:MM:SS)")
	cmd.PersistentFlags().StringVarP(&ModifiedBefore, "modified-before", "b", "", "Modified before this date (format: YYYY-MM-DD or YYYY-MM-DD HH:MM:SS)")
	cmd.PersistentFlags().StringVarP(&ModifiedWithin, "modified-within", "w", "", "Only include files modified within last duration (e.g. 5m = 5 minutes, 2h = 2 hours, 1d = 1 day)")
	cmd.PersistentFlags().StringVarP(&OutputFields, "output-fields", "o", "", "Output fields (brief, standard, full, or comma-separated fields). For list format, only supports: name, path, no,name, no,path (default: path). For tree format, only supports: name, size, created, modified, hash")
	cmd.PersistentFlags().StringVarP(&SortOption, "sort", "r", "path:asc", "Sort option (path, name, size, modified, created with optional :asc or :desc)")
	cmd.PersistentFlags().StringVarP(&DisplayFormat, "format", "f", "table", "Display format (table, list, tree, json, yaml, csv, tsv)")
	cmd.PersistentFlags().BoolVarP(&ShowSummary, "summary", "u", false, "Show search results summary")
	cmd.PersistentFlags().BoolVarP(&ShowElapsedTime, "print-elapsed-time", "t", false, "Show program runtime duration")
	cmd.PersistentFlags().BoolVar(&PrintUniqueDir, "print-unique-dir", true, "Print unique directories only once in table formats")
	cmd.PersistentFlags().StringVar(&HashAlg, "hash-alg", "sha-256", "Hash algorithm to use (md5, sha-1, sha-256, sha-512, crc32)")
	cmd.PersistentFlags().IntVar(&HashWidth, "hash-width", 8, "Hash display width (0 for full hash)")
	cmd.PersistentFlags().IntVar(&NameWidth, "name-width", 0, "Maximum filename display width (0 for no truncation)")
	cmd.PersistentFlags().BoolVarP(&Colourful, "colourful", "c", false, "Optimize console layout with colors for list, table, and tree formats")
}

// RunSearch executes the file search with the configured parameters
func RunSearch(cmd *cobra.Command, args []string) {
	// Record start time
	startTime := time.Now()

	// Process comma-separated values
	IncludeExt = ProcessCommaSeparated(IncludeExt)
	ExcludeExt = ProcessCommaSeparated(ExcludeExt)
	IncludeName = ProcessCommaSeparated(IncludeName)
	ExcludeName = ProcessCommaSeparated(ExcludeName)
	MatchName = ProcessCommaSeparated(MatchName)

	// Check if hash field is requested in output fields
	hasHashField := false
	fields := GetFields(OutputFields)
	for _, field := range fields {
		if field == "hash" {
			hasHashField = true
			break
		}
	}

	// If no directories specified, use current directory
	if len(Dirs) == 0 {
		currentDir, err := os.Getwd()
		if err != nil {
			fmt.Printf("Error getting current directory: %v\n", err)
			os.Exit(1)
		}
		Dirs = append(Dirs, currentDir)
	}

	// Scan files
	files, err := scanner.Scan(Dirs, HashAlg, HashWidth, hasHashField)
	if err != nil {
		fmt.Printf("Error scanning files: %v\n", err)
		os.Exit(1)
	}

	// Filter files
	files = filter.Filter(files, IncludeExt, ExcludeExt, IncludeName, ExcludeName, MatchName, MinSize, MaxSize, ModifiedAfter, ModifiedBefore, ModifiedWithin)

	// Sort files
	files = sorter.Sort(files, SortOption)

	// Set default printUniqueDir to true for table format if not specified
	if DisplayFormat == "table" && !PrintUniqueDir {
		PrintUniqueDir = true
	}

	// Format and display results
	formatter.Format(files, OutputFields, DisplayFormat, HashWidth, NameWidth, PrintUniqueDir, Colourful)

	// Show summary if requested
	if ShowSummary {
		summary.Generate(files)
	}

	// Show elapsed time if requested
	if ShowElapsedTime {
		duration := time.Since(startTime)
		fmt.Printf("\nProgram runtime: %v\n", duration)
	}
}

// ProcessCommaSeparated processes comma-separated values into a slice
func ProcessCommaSeparated(values []string) []string {
	var result []string
	for _, v := range values {
		parts := strings.Split(v, ",")
		for _, part := range parts {
			if part != "" {
				result = append(result, part)
			}
		}
	}
	return result
}

// GetFields determines which fields to display based on outputFields
func GetFields(outputFields string) []string {
	switch outputFields {
	case "brief":
		return []string{"name"}
	case "standard":
		return []string{"name", "size"}
	case "full":
		return []string{"name", "created", "modified", "size", "path"}
	default:
		// Custom fields
		if outputFields == "" {
			return []string{"path"}
		}
		return strings.Split(outputFields, ",")
	}
}
