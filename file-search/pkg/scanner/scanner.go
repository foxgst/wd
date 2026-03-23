package scanner

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"hash/crc32"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

// FileInfo represents file metadata
type FileInfo struct {
	Name     string
	Dir      string
	Size     int64
	Created  int64
	Modified int64
	Hash     string
}

// Scan scans the specified directories and returns a list of FileInfo
func Scan(dirs []string, hashAlg string, hashWidth int, hasHashField bool) ([]FileInfo, error) {
	// If no directories specified, use default directories
	if len(dirs) == 0 {
		dirs = getDefaultDirs()
	}

	var files []FileInfo
	for _, dir := range dirs {
		if err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil // Skip files/dirs with errors
			}
			if !info.IsDir() {
				// Get file metadata
				fileInfo, err := os.Stat(path)
				if err != nil {
					return nil // Skip files with errors
				}

				// Get creation time (platform-specific)
				createdTime := fileInfo.ModTime().Unix()
				if runtime.GOOS == "windows" {
					// On Windows, get creation time from file info
					if winFileInfo, ok := fileInfo.Sys().(*syscall.Win32FileAttributeData); ok {
						creationTime := time.Unix(0, winFileInfo.CreationTime.Nanoseconds())
						createdTime = creationTime.Unix()
					} else {
						createdTime = fileInfo.ModTime().Unix()
					}
				}

				// Calculate file hash only if requested
				hash := ""
				if hasHashField {
					hash, err = calculateFileHash(path, hashAlg, hashWidth)
					if err != nil {
						hash = "" // Skip hash calculation if error
					}
				}

				files = append(files, FileInfo{
					Name:     info.Name(),
					Dir:      filepath.Dir(path),
					Size:     info.Size(),
					Created:  createdTime,
					Modified: info.ModTime().Unix(),
					Hash:     hash,
				})
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}

	return files, nil
}

// getDefaultDirs returns default search directories
func getDefaultDirs() []string {
	var dirs []string

	// Add user documents directory
	if docsDir, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(docsDir, "Documents"))
		dirs = append(dirs, filepath.Join(docsDir, "Downloads"))
	}

	// Add non-C drive directories (Windows-specific)
	if runtime.GOOS == "windows" {
		for _, drive := range []string{"D:", "E:", "F:", "G:", "H:"} {
			if _, err := os.Stat(drive); err == nil {
				dirs = append(dirs, drive)
			}
		}
	}

	return dirs
}

// calculateFileHash calculates the hash of a file using the specified algorithm
func calculateFileHash(filePath, algorithm string, hashWidth int) (string, error) {
	// Open the file
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Create hash object based on algorithm
	var h hash.Hash
	switch algorithm {
	case "md5":
		h = md5.New()
	case "sha-1":
		h = sha1.New()
	case "sha-256":
		h = sha256.New()
	case "sha-512":
		h = sha512.New()
	case "crc32":
		h = crc32.NewIEEE()
	default:
		h = sha256.New() // Default to sha-256
	}

	// Read file content and update hash
	buf := make([]byte, 4096)
	for {
		n, err := file.Read(buf)
		if err != nil {
			break
		}
		h.Write(buf[:n])
	}

	// Get hex representation of hash
	hashBytes := h.Sum(nil)
	hashString := hex.EncodeToString(hashBytes)

	// Truncate hash based on hashWidth
	if hashWidth > 0 && len(hashString) > hashWidth {
		hashString = hashString[:hashWidth]
	}

	return hashString, nil
}
