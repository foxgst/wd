package filter

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/foxgst/wd/file-search/pkg/scanner"
)

// Predefined extension collections
var (
	// IMG common image extensions
	imgExtensions = []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".tif", ".webp", ".heic", ".heif", ".raw"}
	// WPS common WPS document extensions
	wpsExtensions = []string{".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".wps", ".et", ".dps"}
	// MSO common Microsoft Office document extensions
	msoExtensions = []string{".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx"}
)

// expandPredefinedExtensions expands predefined extension collections like IMG and WPS
func expandPredefinedExtensions(exts []string) []string {
	var expanded []string
	for _, e := range exts {
		switch strings.ToUpper(e) {
		case "IMG", ".IMG":
			expanded = append(expanded, imgExtensions...)
		case "WPS", ".WPS":
			expanded = append(expanded, wpsExtensions...)
		case "MSO", ".MSO":
			expanded = append(expanded, msoExtensions...)
		default:
			// Ensure extension starts with a dot
			if !strings.HasPrefix(e, ".") {
				e = "." + e
			}
			expanded = append(expanded, e)
		}
	}
	return expanded
}

// Filter filters files based on various criteria
func Filter(files []scanner.FileInfo, includeExt, excludeExt, includeName, excludeName, matchName []string, minSize, maxSize string, modifiedAfter, modifiedBefore, modifiedWithin string) []scanner.FileInfo {
	var filtered []scanner.FileInfo

	// Expand predefined extension collections
	includeExt = expandPredefinedExtensions(includeExt)
	excludeExt = expandPredefinedExtensions(excludeExt)

	// Pre-process absolute date filters
	var afterTime, beforeTime time.Time
	var hasAfter, hasBefore bool
	var err error

	if modifiedAfter != "" {
		afterTime, err = parseDateTime(modifiedAfter)
		if err != nil {
			fmt.Printf("Warning: invalid modified-after format: %v\n", err)
		} else {
			hasAfter = true
		}
	}

	if modifiedBefore != "" {
		beforeTime, err = parseDateTime(modifiedBefore)
		if err != nil {
			fmt.Printf("Warning: invalid modified-before format: %v\n", err)
		} else {
			hasBefore = true
		}
	}

	// Pre-process relative duration filter
	var cutoffTime int64
	var hasWithin bool
	if modifiedWithin != "" {
		duration, err := parseDuration(modifiedWithin)
		if err != nil {
			fmt.Printf("Warning: invalid modified-within format: %v\n", err)
		} else {
			cutoffTime = time.Now().Add(-duration).Unix()
			hasWithin = true
		}
	}

	for _, file := range files {
		// Filter by extension
		if !filterByExtension(file, includeExt, excludeExt) {
			continue
		}

		// Filter by filename keywords
		if !filterByFilename(file, includeName, excludeName, matchName) {
			continue
		}

		// Filter by file size
		if !filterBySize(file, minSize, maxSize) {
			continue
		}

		// Filter by absolute modified date
		if !filterByModifiedAbsolute(file, hasAfter, afterTime, hasBefore, beforeTime) {
			continue
		}

		// Filter by relative modified duration
		if !filterByModifiedWithin(file, hasWithin, cutoffTime) {
			continue
		}

		filtered = append(filtered, file)
	}

	return filtered
}

// filterByExtension filters files by extension
func filterByExtension(file scanner.FileInfo, includeExt, excludeExt []string) bool {
	ext := strings.ToLower(filepath.Ext(file.Name))

	// If exclude extensions are specified and the file has one of them, exclude it
	for _, e := range excludeExt {
		if strings.ToLower(e) == ext {
			return false
		}
	}

	// If include extensions are specified and the file doesn't have any of them, exclude it
	if len(includeExt) > 0 {
		found := false
		for _, e := range includeExt {
			if strings.ToLower(e) == ext {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// filterByFilename filters files by filename keywords
func filterByFilename(file scanner.FileInfo, includeName, excludeName, matchName []string) bool {
	filename := strings.ToLower(file.Name)

	// If exclude keywords are specified and the filename contains any of them, exclude it
	for _, keyword := range excludeName {
		if strings.Contains(filename, strings.ToLower(keyword)) {
			return false
		}
	}

	// If include keywords are specified and the filename doesn't contain all of them, exclude it
	for _, keyword := range includeName {
		if !strings.Contains(filename, strings.ToLower(keyword)) {
			return false
		}
	}

	// If match keywords are specified and the filename doesn't contain any of them, exclude it
	if len(matchName) > 0 {
		found := false
		for _, keyword := range matchName {
			if strings.Contains(filename, strings.ToLower(keyword)) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}

// parseDateTime parses a date/time string into a time.Time
// Supports formats: YYYY-MM-DD or YYYY-MM-DD HH:MM:SS
func parseDateTime(dateStr string) (time.Time, error) {
	// Try full datetime format
	t, err := time.Parse("2006-01-02 15:04:05", dateStr)
	if err == nil {
		return t, nil
	}

	// Try date only format
	t, err = time.Parse("2006-01-02", dateStr)
	if err == nil {
		// For date only, assume start of day
		return t, nil
	}

	return time.Time{}, err
}

// parseDuration parses a duration string like "5m", "2h", "1d" into a time.Duration
// Supports: m/min = minutes, h/hr = hours, d/day = days
// Also falls back to Go's standard time.ParseDuration for other units
func parseDuration(durStr string) (time.Duration, error) {
	var value float64
	var unit string

	// Try to parse the duration string with value + unit
	_, err := fmt.Sscanf(durStr, "%f%s", &value, &unit)
	if err != nil {
		// If no unit, assume minutes
		_, err = fmt.Sscanf(durStr, "%f", &value)
		if err != nil {
			return 0, err
		}
		unit = "m"
	}

	// Convert to duration based on unit
	switch strings.ToLower(unit) {
	case "m", "min":
		return time.Duration(value * float64(time.Minute)), nil
	case "h", "hr":
		return time.Duration(value * float64(time.Hour)), nil
	case "d", "day":
		return time.Duration(value * float64(24 * time.Hour)), nil
	default:
		// Try to parse as Go standard duration for other units (like 30s, 1w not supported though)
		return time.ParseDuration(durStr)
	}
}

// filterByModifiedAbsolute filters files by absolute modification dates
func filterByModifiedAbsolute(file scanner.FileInfo, hasAfter bool, afterTime time.Time, hasBefore bool, beforeTime time.Time) bool {
	// Filter by modified after if specified
	if hasAfter && file.Modified < afterTime.Unix() {
		return false
	}

	// Filter by modified before if specified
	if hasBefore && file.Modified > beforeTime.Unix() {
		return false
	}

	return true
}

// filterByModifiedWithin filters files by modified within recent duration
func filterByModifiedWithin(file scanner.FileInfo, hasWithin bool, cutoffTime int64) bool {
	// If no within filter, accept all
	if !hasWithin {
		return true
	}
	// Only keep files modified after cutoff time
	return file.Modified >= cutoffTime
}

// parseSize parses a size string (e.g., "100B", "10KB", "2MB", "1.5GB") and returns the size in bytes
func parseSize(sizeStr string) (int64, error) {
	var size float64
	var unit string

	// Try to parse the size string with decimal support
	_, err := fmt.Sscanf(sizeStr, "%f%s", &size, &unit)
	if err != nil {
		// If no unit is specified, assume bytes
		_, err = fmt.Sscanf(sizeStr, "%f", &size)
		if err != nil {
			return 0, err
		}
		unit = "B"
	}

	// Convert to bytes based on unit
	switch strings.ToUpper(unit) {
	case "B":
		// Already in bytes
	case "KB":
		size *= 1024
	case "MB":
		size *= 1024 * 1024
	case "GB":
		size *= 1024 * 1024 * 1024
	case "TB":
		size *= 1024 * 1024 * 1024 * 1024
	default:
		// Invalid unit, return error
		return 0, fmt.Errorf("invalid size unit: %s", unit)
	}

	// Convert to int64 (round to nearest byte)
	return int64(size + 0.5), nil
}

// filterBySize filters files by size
func filterBySize(file scanner.FileInfo, minSize, maxSize string) bool {
	// Parse min size if specified
	if minSize != "" {
		min, err := parseSize(minSize)
		if err == nil && file.Size < min {
			return false
		}
	}

	// Parse max size if specified
	if maxSize != "" {
		max, err := parseSize(maxSize)
		if err == nil && file.Size > max {
			return false
		}
	}

	return true
}
