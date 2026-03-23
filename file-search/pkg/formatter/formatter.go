package formatter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/foxgst/wd/file-search/pkg/scanner"
	"gopkg.in/yaml.v3"
)

// Format formats and displays files based on the specified output fields and display formats
func Format(files []scanner.FileInfo, outputFields, displayFormat string, hashWidth int, nameWidth int, printUniqueDir bool, colourful bool) {
	// Set default output fields for json, yaml, csv, and tsv formats if not specified or using brief
	switch displayFormat {
	case "json", "yaml", "csv", "tsv":
		switch outputFields {
		case "", "standard":
			outputFields = "name,dir,created,modified,size"
		case "brief":
			outputFields = "name"
		}
	case "table":
		switch outputFields {
		case "", "brief":
			outputFields = "no,name"
		case "standard":
			outputFields = "no,modified,size,name"
		}
	default:
		switch outputFields {
		case "brief":
			outputFields = "name"
		case "full":
			outputFields = "no,created,modified,size,hash,name,dir"
		}
	}

	switch displayFormat {
	case "json":
		formatJSON(files, outputFields)
	case "yaml":
		formatYAML(files, outputFields)
	case "csv":
		formatCSV(files, outputFields, ",")
	case "tsv":
		formatCSV(files, outputFields, "\t")
	case "list":
		formatList(files, outputFields, colourful)
	case "tree":
		formatTree(files, outputFields, colourful)
	default:
		formatTable(files, outputFields, hashWidth, nameWidth, printUniqueDir, colourful)
	}
}

// ANSI color codes - Pro theme
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
	colorGray   = "\033[90m"
	colorPurple = "\033[35m"
	colorBold   = "\033[1m"
)

// formatTable formats files as a table
func formatTable(files []scanner.FileInfo, outputFields string, hashWidth int, nameWidth int, printUniqueDir bool, colourful bool) {
	// Set default output fields for table format if not specified or using standard
	var fields []string
	if outputFields == "" || outputFields == "standard" {
		fields = []string{"no", "modified", "size", "name"}
	} else {
		// Determine which fields to display
		fields = getFields(outputFields)
	}

	// Set printUniqueDir to true if not specified
	if !printUniqueDir {
		printUniqueDir = true
	}

	// Calculate the width needed for the numbering if 'no' field is present
	noWidth := 5
	for _, field := range fields {
		if field == "no" {
			// Calculate width based on number of files
			numFiles := len(files)
			noWidth = 1
			for n := numFiles; n >= 10; n /= 10 {
				noWidth++
			}
			break
		}
	}

	// Calculate hash column width based on hashWidth parameter
	hashColWidth := 8 // Default width
	if hashWidth == 0 {
		hashColWidth = 64 // Full hash width
	} else if hashWidth > 0 {
		hashColWidth = hashWidth
	}

	// Calculate name column width
	nameColWidth := 60 // Default width
	if nameWidth == 0 {
		// Calculate adaptive width based on longest filename
		nameColWidth = len(getFieldHeader("name")) // Start with header width
		for _, file := range files {
			name := getFieldValue(file, "name")
			width := getDisplayWidth(name)
			if width > nameColWidth {
				nameColWidth = width
			}
		}
		// Add some padding
		nameColWidth += 2
	} else {
		// For truncated names, use a fixed width that's large enough
		// to accommodate the truncated names
		nameColWidth = nameWidth + 10
	}

	// Print header
	for _, field := range fields {
		if colourful {
			fmt.Print(colorBold + colorBlue)
		}
		if field == "name" {
			fmt.Printf("%s ", padString(getFieldHeader(field), nameColWidth))
		} else if field == "size" {
			fmt.Printf("%s ", padString(getFieldHeader(field), 11))
		} else if field == "no" {
			fmt.Printf("%s ", padString(getFieldHeader(field), noWidth))
		} else if field == "hash" {
			fmt.Printf("%s ", padString(getFieldHeader(field), hashColWidth))
		} else {
			fmt.Printf("%s ", padString(getFieldHeader(field), 20))
		}
		if colourful {
			fmt.Print(colorReset)
		}
	}
	fmt.Println()

	// Print separator
	for _, field := range fields {
		if colourful {
			fmt.Print(colorGray)
		}
		if field == "name" {
			fmt.Printf("%s ", padString(strings.Repeat("-", nameColWidth), nameColWidth))
		} else if field == "size" {
			fmt.Printf("%s ", padString(strings.Repeat("-", 11), 11))
		} else if field == "no" {
			fmt.Printf("%s ", padString(strings.Repeat("-", noWidth), noWidth))
		} else if field == "hash" {
			fmt.Printf("%s ", padString(strings.Repeat("-", hashColWidth), hashColWidth))
		} else {
			fmt.Printf("%s ", padString(strings.Repeat("-", 20), 20))
		}
		if colourful {
			fmt.Print(colorReset)
		}
	}
	fmt.Println()

	// Print files
	var lastDir string
	// Use a map to track directories like in summary.go
	directories := make(map[string]int)
	dirCount := 0
	dirExists := false
	for i, file := range files {
		// Print directory if printUniqueDir is true and directory has changed
		if printUniqueDir && file.Dir != lastDir {
			if dirCount, dirExists = directories[file.Dir]; !dirExists {
				dirCount = len(directories) + 1
				directories[file.Dir] = dirCount
			}
			// Add padding to match no field width
			if colourful {
				fmt.Print(colorGray)
			}
			fmt.Printf("\n%s [%d] %s\n", strings.Repeat(" ", noWidth), dirCount, file.Dir)
			if colourful {
				fmt.Print(colorReset)
			}
			lastDir = file.Dir
		}

		for _, field := range fields {
			if colourful {
				switch field {
				case "name":
					// Use default text color for filename
				case "size":
					fmt.Print(colorCyan)
				case "modified", "created":
					fmt.Print(colorGray)
				case "hash":
					fmt.Print(colorRed)
				case "no":
					fmt.Print(colorYellow)
				default:
					// Use default text color
				}
			}
			if field == "name" {
				value := getFieldValue(file, field)
				if nameWidth > 0 {
					value = TruncateString(value, nameWidth)
					// For truncated names, print with padding to ensure consistent width
					fmt.Printf("%s ", padString(value, nameColWidth))
				} else {
					fmt.Printf("%s ", padString(value, nameColWidth))
				}
			} else if field == "size" {
				// Right-align size column
				value := getFieldValue(file, field)
				width := 11
				padding := width - getDisplayWidth(value)
				if padding < 0 {
					padding = 0
				}
				fmt.Printf("%s%s ", strings.Repeat(" ", padding), value)
			} else if field == "no" {
				// Display file number (right-aligned)
				value := fmt.Sprintf("%d", i+1)
				padding := noWidth - getDisplayWidth(value)
				if padding < 0 {
					padding = 0
				}
				fmt.Printf("%s%s ", strings.Repeat(" ", padding), value)
			} else if field == "hash" {
				value := getFieldValue(file, field)
				fmt.Printf("%s ", padString(value, hashColWidth))
			} else {
				fmt.Printf("%s ", padString(getFieldValue(file, field), 20))
			}
			if colourful {
				fmt.Print(colorReset)
			}
		}
		fmt.Println()
	}
}

// formatList formats files as a list
func formatList(files []scanner.FileInfo, outputFields string, colourful bool) {
	// Validate and set default output fields for list format
	var fields []string
	switch outputFields {
	case "name":
		fields = []string{"name"}
	case "path":
		fields = []string{"path"}
	case "no,name":
		fields = []string{"no", "name"}
	case "no,path":
		fields = []string{"no", "path"}
	default:
		// Default to path
		fields = []string{"path"}
	}

	// Calculate the width needed for the numbering
	numFiles := len(files)
	numWidth := 1
	for n := numFiles; n >= 10; n /= 10 {
		numWidth++
	}

	for i, file := range files {
		for _, field := range fields {
			if field == "no" {
				// Display file number
				if colourful {
					fmt.Print(colorYellow)
				}
				fmt.Printf("%*d. ", numWidth, i+1)
				if colourful {
					fmt.Print(colorReset)
				}
			} else if field == "name" {
				// Use default text color for filename
				value := getFieldValue(file, field)
				fmt.Printf("%s", value)
			} else if field == "path" {
				// Use default text color for path
				value := getFieldValue(file, field)
				fmt.Printf("%s", value)
			}
		}
		fmt.Println()
	}
}

// formatTree formats files as a tree
func formatTree(files []scanner.FileInfo, outputFields string, colourful bool) {
	// Validate output fields for tree format (only name, size, created, modified, hash are allowed)
	validFields := map[string]bool{
		"name":     true,
		"size":     true,
		"created":  true,
		"modified": true,
		"hash":     true,
	}

	// Filter output fields to only include valid ones
	var filteredFields []string
	for _, field := range getFields(outputFields) {
		if validFields[field] {
			filteredFields = append(filteredFields, field)
		}
	}

	// If no valid fields, default to just name
	if len(filteredFields) == 0 {
		filteredFields = []string{"name"}
	}

	// Build directory tree
	tree := buildDirectoryTree(files)
	// Create a map of file paths to FileInfo for quick lookup
	fileMap := make(map[string]scanner.FileInfo)
	for _, file := range files {
		filePath := file.Dir
		if filePath != "" {
			filePath += "\\"
		}
		filePath += file.Name
		fileMap[filePath] = file
	}
	// Display tree
	displayTree(tree, "", true, strings.Join(filteredFields, ","), fileMap, colourful)
}

// DirectoryNode represents a node in the directory tree
type DirectoryNode struct {
	Name     string
	Path     string
	IsDir    bool
	Children []*DirectoryNode
}

// buildDirectoryTree builds a directory tree from the list of files
func buildDirectoryTree(files []scanner.FileInfo) *DirectoryNode {
	root := &DirectoryNode{Name: "root", Path: "", IsDir: true, Children: []*DirectoryNode{}}

	for _, file := range files {
		// Split path into directories
		parts := splitPath(file.Dir)
		current := root

		// Create directory nodes
		for _, part := range parts {
			// Check if directory already exists
			var child *DirectoryNode
			exists := false

			for _, c := range current.Children {
				if c.Name == part {
					child = c
					exists = true
					break
				}
			}

			if !exists {
				path := current.Path
				if path != "" {
					path += "\\"
				}
				path += part

				child = &DirectoryNode{
					Name:     part,
					Path:     path,
					IsDir:    true,
					Children: []*DirectoryNode{},
				}
				current.Children = append(current.Children, child)
			}

			current = child
		}

		// Add file node
		filePath := file.Dir
		if filePath != "" {
			filePath += "\\"
		}
		filePath += file.Name

		current.Children = append(current.Children, &DirectoryNode{
			Name:     file.Name,
			Path:     filePath,
			IsDir:    false,
			Children: []*DirectoryNode{},
		})
	}

	return root
}

// splitPath splits a path into its components
func splitPath(path string) []string {
	var parts []string
	current := ""

	for i, char := range path {
		if char == '\\' || char == '/' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(char)
			if i == len(path)-1 {
				parts = append(parts, current)
			}
		}
	}

	return parts
}

// displayTree displays the directory tree
func displayTree(node *DirectoryNode, prefix string, isLast bool, outputFields string, fileMap map[string]scanner.FileInfo, colourful bool) {
	// Skip root node
	if node.Name == "root" {
		for i, child := range node.Children {
			isLastChild := i == len(node.Children)-1
			displayTree(child, "", isLastChild, outputFields, fileMap, colourful)
		}
		return
	}

	// Determine which fields to display
	fields := getFields(outputFields)

	// Display current node
	nodeName := node.Name

	if isLast {
		if colourful {
			if node.IsDir {
				fmt.Print(colorGray)
			}
			// Use default text color for files
		}
		fmt.Printf("%s└── %s", prefix, nodeName)
		if colourful {
			fmt.Print(colorReset)
		}
		// Display additional fields for files
		if !node.IsDir {
			if file, ok := fileMap[node.Path]; ok {
				for _, field := range fields {
					if field != "name" && field != "path" && field != "no" && field != "dir" && field != "" {
						if colourful {
							switch field {
							case "size":
								fmt.Print(colorCyan)
							case "modified", "created":
								fmt.Print(colorGray)
							case "hash":
								fmt.Print(colorRed)
							default:
								// Use default text color
							}
						}
						fmt.Printf(" [%s: %s]", getFieldHeader(field), getFieldValue(file, field))
						if colourful {
							fmt.Print(colorReset)
						}
					}
				}
			}
		}
		fmt.Println()
		newPrefix := prefix + "    "
		for i, child := range node.Children {
			isLastChild := i == len(node.Children)-1
			displayTree(child, newPrefix, isLastChild, outputFields, fileMap, colourful)
		}
	} else {
		if colourful {
			if node.IsDir {
				fmt.Print(colorGray)
			}
			// Use default text color for files
		}
		fmt.Printf("%s├── %s", prefix, nodeName)
		if colourful {
			fmt.Print(colorReset)
		}
		// Display additional fields for files
		if !node.IsDir {
			if file, ok := fileMap[node.Path]; ok {
				for _, field := range fields {
					if field != "name" && field != "path" && field != "no" && field != "dir" && field != "" {
						if colourful {
							switch field {
							case "size":
								fmt.Print(colorCyan)
							case "modified", "created":
								fmt.Print(colorGray)
							case "hash":
								fmt.Print(colorRed)
							default:
								// Use default text color
							}
						}
						fmt.Printf(" [%s: %s]", getFieldHeader(field), getFieldValue(file, field))
						if colourful {
							fmt.Print(colorReset)
						}
					}
				}
			}
		}
		fmt.Println()
		newPrefix := prefix + "│   "
		for i, child := range node.Children {
			isLastChild := i == len(node.Children)-1
			displayTree(child, newPrefix, isLastChild, outputFields, fileMap, colourful)
		}
	}
}

func getOutputItems(files []scanner.FileInfo, fields []string) []map[string]interface{} {

	// Create a copy of files with only specified fields and non-empty hash fields
	var filteredFiles []map[string]interface{}
	for i, file := range files {
		fileMap := make(map[string]interface{})

		// Add fields in the specified order
		// Note: JSON marshal in Go will output fields in lexicographical order
		for _, field := range fields {
			if field == "no" {
				fileMap["No"] = i + 1
			} else if field == "name" {
				fileMap["Name"] = file.Name
			} else if field == "dir" {
				fileMap["Dir"] = file.Dir
			} else if field == "path" {
				// Return full file path (dir + name)
				if file.Dir != "" {
					fileMap["Path"] = filepath.Join(file.Dir, file.Name)
				} else {
					fileMap["Path"] = file.Name
				}
			} else if field == "size" {
				fileMap["Size"] = formatSize(file.Size)
			} else if field == "created" {
				fileMap["Created"] = time.Unix(file.Created, 0).Format("2006-01-02 15:04:05")
			} else if field == "modified" {
				fileMap["Modified"] = time.Unix(file.Modified, 0).Format("2006-01-02 15:04:05")
			} else if field == "hash" {
				// Only add Hash field if it's not empty
				if file.Hash != "" {
					fileMap["Hash"] = file.Hash
				}
			}
		}

		filteredFiles = append(filteredFiles, fileMap)
	}
	return filteredFiles
}

// formatJSON formats files as JSON
func formatJSON(files []scanner.FileInfo, outputFields string) {
	// Determine which fields to display
	fields := getFields(outputFields)

	// Get output items
	filteredFiles := getOutputItems(files, fields)

	data, err := json.MarshalIndent(filteredFiles, "", "  ")
	if err != nil {
		fmt.Printf("Error formatting JSON: %v\n", err)
		return
	}
	fmt.Println(string(data))
}

// formatYAML formats files as YAML
func formatYAML(files []scanner.FileInfo, outputFields string) {
	// Determine which fields to display
	fields := getFields(outputFields)

	// Get output items
	filteredFiles := getOutputItems(files, fields)

	data, err := yaml.Marshal(filteredFiles)
	if err != nil {
		fmt.Printf("Error formatting YAML: %v\n", err)
		return
	}
	fmt.Println(string(data))
}

// formatCSV formats files as CSV
func formatCSV(files []scanner.FileInfo, outputFields string, comma string) {
	// Determine which fields to display
	fields := getFields(outputFields)

	// Create CSV writer
	writer := csv.NewWriter(os.Stdout)
	if comma != "" {
		writer.Comma = rune(comma[0])
	}
	defer writer.Flush()

	// Write header
	header := make([]string, len(fields))
	for i, field := range fields {
		header[i] = getFieldHeader(field)
	}
	writer.Write(header)

	// Write files
	for i, file := range files {
		row := make([]string, len(fields))
		for j, field := range fields {
			if field == "no" {
				row[j] = fmt.Sprintf("%d", i+1)
			} else {
				row[j] = getFieldValue(file, field)
			}
		}
		writer.Write(row)
	}
}

// getFields determines which fields to display based on outputFields
func getFields(outputFields string) []string {
	switch outputFields {
	case "brief":
		return []string{"name"}
	case "standard":
		return []string{"name", "size"}
	case "full":
		return []string{"name", "created", "modified", "size", "path"}
	default:
		// Custom fields
		return strings.Split(outputFields, ",")
	}
}

// getFieldHeader returns the header for a field
func getFieldHeader(field string) string {
	switch field {
	case "name":
		return "Name"
	case "path":
		return "Path"
	case "dir":
		return "Dir"
	case "size":
		return "Size"
	case "created":
		return "Created"
	case "modified":
		return "Modified"
	case "no":
		return "No"
	case "hash":
		return "Hash"
	default:
		return field
	}
}

// getFieldValue returns the value of a field for a file
func getFieldValue(file scanner.FileInfo, field string) string {
	switch field {
	case "name":
		return file.Name
	case "path":
		// Return full file path (dir + name)
		if file.Dir != "" {
			return filepath.Join(file.Dir, file.Name)
		}
		return file.Name
	case "dir":
		// Return only directory
		return file.Dir
	case "size":
		return formatSize(file.Size)
	case "created":
		return time.Unix(file.Created, 0).Format("2006-01-02 15:04:05")
	case "modified":
		return time.Unix(file.Modified, 0).Format("2006-01-02 15:04:05")
	case "hash":
		return file.Hash
	default:
		return ""
	}
}

// formatSize formats a file size for display
func formatSize(size int64) string {
	if size < 1024 {
		return fmt.Sprintf("%d B", size)
	} else if size < 1024*1024 {
		return fmt.Sprintf("%.2f KB", float64(size)/1024)
	} else if size < 1024*1024*1024 {
		return fmt.Sprintf("%.2f MB", float64(size)/(1024*1024))
	} else if size < 1024*1024*1024*1024 {
		return fmt.Sprintf("%.2f GB", float64(size)/(1024*1024*1024))
	} else if size < 1024*1024*1024*1024*1024 {
		return fmt.Sprintf("%.2f TB", float64(size)/(1024*1024*1024*1024))
	} else {
		return fmt.Sprintf("%.2f PB", float64(size)/(1024*1024*1024*1024*1024))
	}
}

// getDisplayWidth calculates the display width of a string, considering Chinese characters and punctuation as 2 columns
func getDisplayWidth(s string) int {
	width := 0
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || isChinesePunctuation(r) {
			width += 2
		} else {
			width += 1
		}
	}
	return width
}

// isChinesePunctuation checks if a rune is a Chinese punctuation mark
func isChinesePunctuation(r rune) bool {
	// Common Chinese punctuation marks
	chinesePunctuations := []rune{
		'，', '。', '！', '？', '；', '：', '"', '”', '“', '‘', '’',
		'（', '）', '【', '】', '［', '］', '｛', '｝', '《', '》', '、',
		'～', '—', '…', '·', '～', '＠', '＃', '￥', '％', '＆', '＊',
		'＋', '－', '＝', '｜', '＼', '［', '］', '｛', '｝', '；', '：',
		'”', '’', '。', '，', '、', '？', '！', '～', '＄', '％', '＾',
		'＆', '＊', '（', '）', '＿', '＋', '｜', '＠', '＃', '￥', '＝',
		'｀', '～', '｛', '｝', '［', '］', '：', '；', '“', '”', '‘', '’',
		'《', '》', '，', '。', '、', '？', '！', '…', '—', '～', '·',
	}
	for _, p := range chinesePunctuations {
		if r == p {
			return true
		}
	}
	return false
}

// padString pads a string to the specified display width
func padString(s string, width int) string {
	currentWidth := getDisplayWidth(s)
	if currentWidth >= width {
		// If the string is already truncated, return it as is
		// to avoid double truncation
		return s
	}
	// Pad with spaces
	return s + strings.Repeat(" ", width-currentWidth)
}

// TruncateString truncates a string to the specified length, showing first and last characters with ... in between
// Priority: preserve full extension, then preserve head and tail, middle part becomes ...
// Avoids truncating Chinese characters in the middle
// maxLength is the maximum display width in half-width characters
func TruncateString(s string, maxLength int) string {
	// If maxLength is 0 or <=5, return original string
	if maxLength <= 5 {
		return s
	}

	// Convert string to rune slice for proper UTF-8 handling
	runes := []rune(s)
	runeCount := len(runes)

	// Calculate the display width of the original string
	originalWidth := getDisplayWidth(s)

	// If the string is already shorter than or equal to maxLength, return it as is
	if originalWidth <= maxLength {
		return s
	}

	// Find the last dot to separate filename and extension
	extIndex := -1
	for i := runeCount - 1; i >= 0; i-- {
		if runes[i] == '.' {
			extIndex = i
			break
		}
	}

	// If there's an extension
	if extIndex != -1 {
		ext := string(runes[extIndex:])
		extWidth := getDisplayWidth(ext)

		// Calculate available length for filename without extension
		availableLength := maxLength - extWidth
		if availableLength <= 2 {
			// If not enough space, return original string
			return s
		}

		// For any filename with separators, try to keep the first and last parts
		separators := []int{}
		for i := 0; i < extIndex; i++ {
			if runes[i] == '-' || runes[i] == '_' || runes[i] == ' ' {
				separators = append(separators, i)
			}
		}

		if len(separators) >= 2 {
			// Use the first separator as the end of the prefix
			prefixLength := separators[0] + 1
			// Use the last separator as the start of the suffix
			suffixStart := separators[len(separators)-1] + 1

			// Calculate the display width of the truncated filename without extension
			prefixWidth := getDisplayWidth(string(runes[:prefixLength]))
			suffixWidth := getDisplayWidth(string(runes[suffixStart:extIndex]))
			truncatedWidth := prefixWidth + 2 + suffixWidth // 2 for ".."

			// If the truncated filename is still too long, use the default algorithm
			if truncatedWidth > availableLength {
				// Calculate how many characters to show at the start and end based on display width
				// We need to find the maximum showLength that doesn't exceed the available width
				showWidth := (availableLength - 2) / 2 // 2 for ".."
				endShowWidth := availableLength - 2 - showWidth

				// Find the actual rune positions based on display width
				showLength := 0
				currentWidth := 0
				for i := 0; i < extIndex; i++ {
					currentWidth += getDisplayWidth(string(runes[i]))
					if currentWidth > showWidth {
						break
					}
					showLength = i + 1
				}

				// Ensure we have at least 1 character for the prefix
				if showLength < 1 {
					showLength = 1
				}

				// Find the endShowLength based on display width
				endShowLength := 0
				currentWidth = 0
				for i := extIndex - 1; i >= 0; i-- {
					currentWidth += getDisplayWidth(string(runes[i]))
					if currentWidth > endShowWidth {
						break
					}
					endShowLength = extIndex - i
				}

				// Ensure we have at least 1 character for the suffix
				if endShowLength < 1 {
					endShowLength = 1
				}

				// Ensure we don't go out of bounds
				startIndex := extIndex - endShowLength
				if startIndex < 0 {
					startIndex = 0
				}

				// Ensure we don't show the same part twice
				if showLength >= startIndex {
					// If the start of the suffix overlaps with the prefix, adjust
					showLength = startIndex / 2
					if showLength < 1 {
						showLength = 1
					}
					startIndex = extIndex - endShowLength
					if startIndex < 0 {
						startIndex = 0
					}
				}

				// Return the truncated string
				return string(runes[:showLength]) + ".." + string(runes[startIndex:extIndex]) + ext
			}

			// Return the truncated string
			return string(runes[:prefixLength]) + ".." + string(runes[suffixStart:extIndex]) + ext
		}

		// If no separators, use a better algorithm to avoid duplicate names
		// Calculate how many characters to show at the start and end based on display width
		showWidth := (availableLength - 2) / 2 // 2 for ".."
		endShowWidth := availableLength - 2 - showWidth

		// Find the actual rune positions based on display width
		showLength := 0
		currentWidth := 0
		for i := 0; i < extIndex; i++ {
			currentWidth += getDisplayWidth(string(runes[i]))
			if currentWidth > showWidth {
				break
			}
			showLength = i + 1
		}

		// Ensure we have at least 1 character for the prefix
		if showLength < 1 {
			showLength = 1
		}

		// Find the endShowLength based on display width
		endShowLength := 0
		currentWidth = 0
		for i := extIndex - 1; i >= 0; i-- {
			currentWidth += getDisplayWidth(string(runes[i]))
			if currentWidth > endShowWidth {
				break
			}
			endShowLength = extIndex - i
		}

		// Ensure we have at least 1 character for the suffix
		if endShowLength < 1 {
			endShowLength = 1
		}

		// Ensure we don't go out of bounds
		startIndex := extIndex - endShowLength
		if startIndex < 0 {
			startIndex = 0
		}

		// Ensure we don't show the same part twice
		if showLength >= startIndex {
			// If the start of the suffix overlaps with the prefix, adjust
			showLength = startIndex / 2
			if showLength < 1 {
				showLength = 1
			}
			startIndex = extIndex - endShowLength
			if startIndex < 0 {
				startIndex = 0
			}
		}

		// Return the truncated string
		return string(runes[:showLength]) + ".." + string(runes[startIndex:extIndex]) + ext
	}

	// If no extension, truncate normally
	// Calculate how many characters to show at the start and end based on display width
	showWidth := (maxLength - 2) / 2 // 2 for ".."
	endShowWidth := maxLength - 2 - showWidth

	// Find the actual rune positions based on display width
	showLength := 0
	currentWidth := 0
	for i := 0; i < runeCount; i++ {
		currentWidth += getDisplayWidth(string(runes[i]))
		if currentWidth > showWidth {
			break
		}
		showLength = i + 1
	}

	// Ensure we have at least 1 character for the prefix
	if showLength < 1 {
		showLength = 1
	}

	// Find the endShowLength based on display width
	endShowLength := 0
	currentWidth = 0
	for i := runeCount - 1; i >= 0; i-- {
		currentWidth += getDisplayWidth(string(runes[i]))
		if currentWidth > endShowWidth {
			break
		}
		endShowLength = runeCount - i
	}

	// Ensure we have at least 1 character for the suffix
	if endShowLength < 1 {
		endShowLength = 1
	}

	// Ensure we don't show the same part twice
	if showLength >= runeCount-endShowLength {
		// If the start of the suffix overlaps with the prefix, adjust
		showLength = (runeCount - 2) / 2
		if showLength < 1 {
			showLength = 1
		}
		endShowLength = runeCount - showLength - 2
		if endShowLength < 1 {
			endShowLength = 1
		}
	}

	// Return the truncated string
	return string(runes[:showLength]) + ".." + string(runes[runeCount-endShowLength:])
}
