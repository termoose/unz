package uniso

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
	"github.com/kdomanski/iso9660"
)

func init() {
	formats.RegisterFormat(
		formats.NewArchiver("iso").
			WithExtensions(".iso").
			WithMagicNumber([]byte("CD001"), 0x8001). // ISO 9660 magic bytes at offset 32769
			WithMagicNumber([]byte("CD001"), 0x8801). // ISO 9660 supplementary descriptor
			WithMagicNumber([]byte("CD001"), 0x9001). // ISO 9660 boot record
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithShouldCreateSubdirFile(ShouldCreateSubdirFile).
			WithShouldCreateSubdirStream(ShouldCreateSubdirStream).
			WithRequiresSeek(true),
	)
}

// ExtractFile extracts an ISO 9660 archive file.
func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	// Open the ISO file
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("could not open ISO file: %w", err)
	}
	defer file.Close()

	// Read the ISO image
	img, err := iso9660.OpenImage(file)
	if err != nil {
		return fmt.Errorf("could not read ISO image: %w", err)
	}

	// Get root directory
	rootDir, err := img.RootDir()
	if err != nil {
		return fmt.Errorf("could not get root directory: %w", err)
	}

	// Calculate total size for progress tracking
	var totalSize int64
	if reporter != nil {
		totalSize = calculateTotalSize(rootDir)
		reporter.SetTotal(totalSize)
	}

	// Track current progress
	var currentProgress int64

	// Extract recursively
	return extractDirectory(img, rootDir, targetDirectory, reporter, &currentProgress)
}

// ExtractFromReader writes an ISO stream to a temporary file, then extracts it.
// ISO files require seeking so cannot be streamed directly.
func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	// Create temporary file in OS-appropriate temp directory
	tempFile, err := os.CreateTemp("", "unz-*.iso")
	if err != nil {
		return fmt.Errorf("could not create temporary file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath) // Clean up temp file when done

	// Write stream to temp file
	if _, err := io.Copy(tempFile, stream); err != nil {
		tempFile.Close()
		return fmt.Errorf("could not write ISO to temporary file: %w", err)
	}
	tempFile.Close()

	// Extract from temp file
	return ExtractFile(targetDirectory, tempPath, reporter)
}

// calculateTotalSize recursively calculates the total size of all files in the ISO
func calculateTotalSize(dir *iso9660.File) int64 {
	var total int64

	children, err := dir.GetChildren()
	if err != nil {
		return 0
	}

	for _, child := range children {
		if child.IsDir() {
			total += calculateTotalSize(child)
		} else {
			total += child.Size()
		}
	}

	return total
}

// sanitizeFilename cleans up ISO 9660 filenames by removing version suffixes and invalid characters
func sanitizeFilename(name string) string {
	// Remove ISO 9660 version suffix (e.g., ";1")
	if idx := strings.Index(name, ";"); idx != -1 {
		name = name[:idx]
	}

	// Remove trailing dots (common in ISO 9660)
	name = strings.TrimRight(name, ".")

	// Remove any null bytes or other control characters
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1 // Remove control characters
		}
		return r
	}, name)

	return name
}

// extractDirectory recursively extracts a directory from the ISO
func extractDirectory(img *iso9660.Image, dir *iso9660.File, targetPath string, reporter progress.Reporter, currentProgress *int64) error {
	// Ensure the directory exists
	if err := os.MkdirAll(targetPath, 0755); err != nil {
		return fmt.Errorf("could not create directory %s: %w", targetPath, err)
	}

	// Get children
	children, err := dir.GetChildren()
	if err != nil {
		return fmt.Errorf("could not get directory children: %w", err)
	}

	for _, child := range children {
		// Sanitize the filename to remove ISO 9660 artifacts
		cleanName := sanitizeFilename(child.Name())
		if cleanName == "" {
			// Skip files with empty names after sanitization
			continue
		}

		childPath := filepath.Join(targetPath, cleanName)

		if reporter != nil {
			reporter.SetFile(cleanName)
		}

		if child.IsDir() {
			// Recursively extract subdirectory
			if err := extractDirectory(img, child, childPath, reporter, currentProgress); err != nil {
				return err
			}
		} else {
			// Extract file
			if err := extractFile(child, childPath, reporter, currentProgress); err != nil {
				return err
			}
		}
	}

	return nil
}

// extractFile extracts a single file from the ISO
func extractFile(file *iso9660.File, targetPath string, reporter progress.Reporter, currentProgress *int64) error {
	// Open the file for reading from the ISO
	reader := file.Reader()
	if reader == nil {
		return fmt.Errorf("could not open file %s in ISO", file.Name())
	}

	// Ensure parent directory exists
	parentDir := filepath.Dir(targetPath)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
	}

	// Create the output file
	outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetPath, err)
	}
	defer outFile.Close()

	// Copy file contents with progress tracking
	if reporter != nil {
		// Use the common progress writer
		writer := progress.NewWriter(outFile, reporter, currentProgress)
		_, err = io.Copy(writer, reader)
	} else {
		_, err = io.Copy(outFile, reader)
	}

	if err != nil {
		return fmt.Errorf("could not write to file %s: %w", targetPath, err)
	}

	return nil
}

// getTopLevelItem extracts the top-level directory or file name from a path
func getTopLevelItem(path string) string {
	// Clean the path
	cleaned := filepath.Clean(path)

	// Handle special cases
	if cleaned == "." || cleaned == "/" {
		return ""
	}

	// Remove leading slashes
	for len(cleaned) > 0 && cleaned[0] == '/' {
		cleaned = cleaned[1:]
	}

	if cleaned == "" {
		return ""
	}

	// Find first separator
	idx := 0
	for idx < len(cleaned) && cleaned[idx] != filepath.Separator && cleaned[idx] != '/' {
		idx++
	}

	if idx == 0 {
		return ""
	}

	return cleaned[:idx]
}

// ShouldCreateSubdirStream checks if extraction should create a subdirectory
// by writing the stream to a temp file and inspecting it.
func ShouldCreateSubdirStream(stream io.Reader) (bool, error) {
	tempFile, err := os.CreateTemp("", "unz-*.iso")
	if err != nil {
		return false, fmt.Errorf("could not create temporary file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	if _, err := io.Copy(tempFile, stream); err != nil {
		tempFile.Close()
		return false, fmt.Errorf("could not write ISO to temporary file: %w", err)
	}
	tempFile.Close()

	return ShouldCreateSubdirFile(tempPath)
}

// ShouldCreateSubdirFile checks if extraction should create a subdirectory
// by inspecting the ISO file. Returns true if the archive has multiple
// top-level items.
func ShouldCreateSubdirFile(filename string) (bool, error) {
	file, err := os.Open(filename)
	if err != nil {
		return false, fmt.Errorf("could not open ISO file: %w", err)
	}
	defer file.Close()

	img, err := iso9660.OpenImage(file)
	if err != nil {
		return false, fmt.Errorf("could not read ISO image: %w", err)
	}

	rootDir, err := img.RootDir()
	if err != nil {
		return false, fmt.Errorf("could not get root directory: %w", err)
	}

	children, err := rootDir.GetChildren()
	if err != nil {
		return false, fmt.Errorf("could not get root directory children: %w", err)
	}

	topLevelMap := make(map[string]bool)

	for _, child := range children {
		// Sanitize the filename first to match what we do during extraction
		cleanName := sanitizeFilename(child.Name())
		if cleanName == "" {
			continue
		}

		topLevel := getTopLevelItem(cleanName)
		if topLevel != "" {
			topLevelMap[topLevel] = true

			// Early exit optimization: if we found more than 1 top-level item,
			// we know we need a subdirectory
			if len(topLevelMap) > 1 {
				return true, nil
			}
		}
	}

	// ISOs typically have many top-level files/directories (boot, efi, isolinux, etc.)
	// Always create a subdirectory for ISOs to avoid flooding the target directory
	// This is the safest default behavior for ISO extraction
	return true, nil
}
