package unzip

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
)

func init() {
	formats.RegisterFormat(
		formats.NewArchiver("zip").
			WithExtensions(".zip").
			WithMagicBytes(0x50, 0x4B, 0x03, 0x04). // PK\x03\x04
			WithMagicBytes(0x50, 0x4B, 0x05, 0x06). // Empty ZIP
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithShouldCreateSubdirFile(ShouldCreateSubdirFile).
			WithShouldCreateSubdirStream(ShouldCreateSubdirStream).
			WithRequiresSeek(true),
	)
}

// ExtractFromReader writes a ZIP stream to a temporary file, then extracts it.
// ZIP files require seeking so cannot be streamed directly.
func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	// Create temporary file in OS-appropriate temp directory
	tempFile, err := os.CreateTemp("", "unz-*.zip")
	if err != nil {
		return fmt.Errorf("could not create temporary file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath) // Clean up temp file when done

	// Write stream to temp file
	if _, err := io.Copy(tempFile, stream); err != nil {
		tempFile.Close()
		return fmt.Errorf("could not write ZIP to temporary file: %w", err)
	}
	tempFile.Close()

	// Extract from temp file
	return ExtractFile(targetDirectory, tempPath, reporter)
}

func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	zipReader, err := zip.OpenReader(filename)
	if err != nil {
		return fmt.Errorf("unzip extract: %w", err)
	}
	defer zipReader.Close()

	// Calculate total uncompressed size for progress tracking
	var totalSize int64
	for _, zipFile := range zipReader.File {
		totalSize += int64(zipFile.UncompressedSize64)
	}

	if reporter != nil {
		reporter.SetTotal(totalSize)
	}

	var currentProgress int64

	for _, zipFile := range zipReader.File {
		if reporter != nil {
			reporter.SetFile(zipFile.Name)
		}

		fileInfo := zipFile.FileInfo()
		targetPath := filepath.Join(targetDirectory, zipFile.Name)

		if fileInfo.IsDir() {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return fmt.Errorf("unzip extract: %w", err)
			}

			continue
		}

		// Ensure parent directory exists for the file
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
		}

		// Open the file in the zip archive
		srcFile, err := zipFile.Open()
		if err != nil {
			return fmt.Errorf("could not open file in zip %s: %w", zipFile.Name, err)
		}

		outputFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, fileInfo.Mode().Perm())
		if err != nil {
			srcFile.Close()
			return fmt.Errorf("could not create output file %s: %w", targetPath, err)
		}

		// Copy file contents with progress tracking
		if reporter != nil {
			// Use the common progress writer
			writer := progress.NewWriter(outputFile, reporter, &currentProgress)
			_, err = io.Copy(writer, srcFile)
		} else {
			_, err = io.Copy(outputFile, srcFile)
		}

		// We can't just defer these as they need to be closed on each loop iteration
		srcFile.Close()
		outputFile.Close()

		if err != nil {
			return fmt.Errorf("could not write to file %s: %w", targetPath, err)
		}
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
	tempFile, err := os.CreateTemp("", "unz-*.zip")
	if err != nil {
		return false, fmt.Errorf("could not create temporary file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	if _, err := io.Copy(tempFile, stream); err != nil {
		tempFile.Close()
		return false, fmt.Errorf("could not write ZIP to temporary file: %w", err)
	}
	tempFile.Close()

	return ShouldCreateSubdirFile(tempPath)
}

// ShouldCreateSubdirFile checks if extraction should create a subdirectory
// by inspecting the ZIP file. Returns true if the archive has multiple
// top-level items. Uses early-exit optimization for performance.
func ShouldCreateSubdirFile(filename string) (bool, error) {
	zipReader, err := zip.OpenReader(filename)
	if err != nil {
		return false, fmt.Errorf("could not open zip file: %w", err)
	}
	defer zipReader.Close()

	topLevelMap := make(map[string]bool)

	for _, f := range zipReader.File {
		topLevel := getTopLevelItem(f.Name)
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
