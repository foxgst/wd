package summary

import (
	"fmt"
	"time"

	"github.com/foxgst/wd/file-search/pkg/scanner"
)

// Generate generates and displays a summary of the search results
func Generate(files []scanner.FileInfo) {
	if len(files) == 0 {
		fmt.Println("No files found")
		return
	}

	// Calculate summary statistics
	totalFiles := len(files)
	totalSize := int64(0)
	var largestFile scanner.FileInfo
	var smallestFile scanner.FileInfo
	var earliestTime int64 = time.Now().Unix()
	var latestTime int64 = 0
	directories := make(map[string]bool)

	for i, file := range files {
		totalSize += file.Size

		// Track largest file
		if i == 0 || file.Size > largestFile.Size {
			largestFile = file
		}

		// Track smallest file
		if i == 0 || file.Size < smallestFile.Size {
			smallestFile = file
		}

		// Track date range
		if file.Created < earliestTime {
			earliestTime = file.Created
		}
		if file.Created > latestTime {
			latestTime = file.Created
		}

		// Track directories
		directories[file.Dir] = true
	}

	// Calculate average size
	averageSize := float64(totalSize) / float64(totalFiles)

	// Format dates
	earliestDate := time.Unix(earliestTime, 0).Format("2006-01-02")
	latestDate := time.Unix(latestTime, 0).Format("2006-01-02")

	// Display summary
	fmt.Println("\nSearch Results Summary:")
	fmt.Printf("- Total files: %d\n", totalFiles)
	fmt.Printf("- Total size: %.2f MB\n", float64(totalSize)/(1024*1024))
	fmt.Printf("- Average size: %.2f KB\n", averageSize/1024)
	fmt.Printf("- Largest file: %s (%.2f MB)\n", largestFile.Name, float64(largestFile.Size)/(1024*1024))
	fmt.Printf("- Smallest file: %s (%.2f KB)\n", smallestFile.Name, float64(smallestFile.Size)/1024)
	fmt.Printf("- Date range: %s to %s\n", earliestDate, latestDate)
	fmt.Printf("- Directories: %d\n", len(directories))
}
