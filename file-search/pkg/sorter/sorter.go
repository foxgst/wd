package sorter

import (
	"sort"
	"strings"

	"github.com/foxgst/wd/file-search/pkg/scanner"
)

// Sort sorts files based on the specified sort option
func Sort(files []scanner.FileInfo, sortOption string) []scanner.FileInfo {
	// Parse sort option
	field, order := parseSortOption(sortOption)

	// Sort files
	sort.Slice(files, func(i, j int) bool {
		switch field {
		case "name":
			if order == "asc" {
				return files[i].Name < files[j].Name
			} else {
				return files[i].Name > files[j].Name
			}
		case "path":
			if order == "asc" {
				return files[i].Dir+files[i].Name < files[j].Dir+files[j].Name
			} else {
				return files[i].Dir+files[i].Name > files[j].Dir+files[j].Name
			}
		case "size":
			if order == "asc" {
				return files[i].Size < files[j].Size
			} else {
				return files[i].Size > files[j].Size
			}
		case "modified":
			if order == "asc" {
				return files[i].Modified < files[j].Modified
			} else {
				return files[i].Modified > files[j].Modified
			}
		case "created":
			if order == "asc" {
				return files[i].Created < files[j].Created
			} else {
				return files[i].Created > files[j].Created
			}
		default:
			// Default to name ascending
			return files[i].Name < files[j].Name
		}
	})

	return files
}

// parseSortOption parses the sort option string
func parseSortOption(sortOption string) (string, string) {
	// Handle numeric sort options
	switch sortOption {
	case "01":
		return "name", "asc"
	case "10":
		return "name", "desc"
	case "02":
		return "size", "asc"
	case "20":
		return "size", "desc"
	case "03":
		return "modified", "asc"
	case "30":
		return "modified", "desc"
	case "04":
		return "created", "asc"
	case "40":
		return "created", "desc"
	}

	// Handle -prefix for descending order
	if strings.HasPrefix(sortOption, "-") {
		return strings.TrimPrefix(sortOption, "-"), "desc"
	}

	// Handle field:order format
	parts := strings.Split(sortOption, ":")
	if len(parts) == 2 {
		field := parts[0]
		order := parts[1]
		if order != "asc" && order != "desc" {
			order = "asc"
		}
		return field, order
	}

	// Default to name ascending
	return sortOption, "asc"
}
