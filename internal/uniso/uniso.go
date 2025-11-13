package uniso

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
	"github.com/kdomanski/iso9660"
)

// ExtractFromPath extracts an ISO 9660 archive file.
func ExtractFromPath(targetDirectory string, filename string, reporter progress.Reporter) error {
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

	// Extract recursively
	return extractDirectory(img, rootDir, targetDirectory, reporter)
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
	return ExtractFromPath(targetDirectory, tempPath, reporter)
}

// extractDirectory recursively extracts a directory from the ISO
func extractDirectory(img *iso9660.Image, dir *iso9660.File, targetPath string, reporter progress.Reporter) error {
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
		childPath := filepath.Join(targetPath, child.Name())

		if reporter != nil {
			reporter.SetFile(child.Name())
		}

		if child.IsDir() {
			// Recursively extract subdirectory
			if err := extractDirectory(img, child, childPath, reporter); err != nil {
				return err
			}
		} else {
			// Extract file
			if err := extractFile(child, childPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// extractFile extracts a single file from the ISO
func extractFile(file *iso9660.File, targetPath string) error {
	// Open the file for reading from the ISO
	reader := file.Reader()
	if reader == nil {
		return fmt.Errorf("could not open file %s in ISO", file.Name())
	}

	// Create the output file
	outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetPath, err)
	}
	defer outFile.Close()

	// Copy file contents
	_, err = io.Copy(outFile, reader)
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
		topLevel := getTopLevelItem(child.Name())
		if topLevel != "" {
			topLevelMap[topLevel] = true

			// Early exit optimization: if we found more than 1 top-level item,
			// we know we need a subdirectory
			if len(topLevelMap) > 1 {
				return true, nil
			}
		}
	}

	// If we have 0 or 1 top-level items, we don't need a subdirectory
	return len(topLevelMap) > 1, nil
}

func init() {
	formats.RegisterFormat(
		formats.NewArchiver("iso").
			WithExtensions(".iso").
			WithMagicNumber([]byte("CD001"), 0x8001). // ISO 9660 magic bytes at offset 32769
			WithMagicNumber([]byte("CD001"), 0x8801). // ISO 9660 supplementary descriptor
			WithMagicNumber([]byte("CD001"), 0x9001). // ISO 9660 boot record
			WithExtractFile(ExtractFromPath).
			WithExtractStream(ExtractFromReader).
			WithShouldCreateSubdirFile(ShouldCreateSubdirFile).
			WithRequiresSeek(true),
	)
}
