package un7zip

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
	"github.com/bodgit/sevenzip"
)

func init() {
	formats.RegisterFormat(
		formats.NewArchiver("7z").
			WithExtensions(".7z", ".cb7").
			WithMagicBytes(0x37, 0x7A, 0xBC, 0xAF, 0x27, 0x1C).
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithRequiresSeek(true),
	)
}

// ExtractFile extracts a 7z archive file using the bodgit/sevenzip library.
func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	// Open the 7z archive
	r, err := sevenzip.OpenReader(filename)
	if err != nil {
		return fmt.Errorf("could not open 7z archive: %w", err)
	}
	defer r.Close()

	// Calculate total uncompressed size for progress tracking
	var totalSize int64
	for _, f := range r.File {
		totalSize += int64(f.UncompressedSize)
	}

	if reporter != nil {
		reporter.SetTotal(totalSize)
	}

	var currentProgress int64

	// Extract each file
	for _, f := range r.File {
		if reporter != nil {
			reporter.SetFile(f.Name)
		}

		targetPath, err := formats.ValidatePath(targetDirectory, f.Name)
		if err != nil {
			return fmt.Errorf("unsafe path in archive %q: %w", f.Name, err)
		}

		// Handle directories
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, f.Mode()); err != nil {
				return fmt.Errorf("could not create directory %s: %w", targetPath, err)
			}
			continue
		}

		// Ensure parent directory exists for the file
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
		}

		// Open the file in the 7z archive
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("could not open file in archive %s: %w", f.Name, err)
		}

		// Create the output file
		outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode())
		if err != nil {
			rc.Close()
			return fmt.Errorf("could not create output file %s: %w", targetPath, err)
		}

		// Copy file contents with progress tracking
		if reporter != nil {
			// Use the common progress writer
			writer := progress.NewWriter(outFile, reporter, &currentProgress)
			_, err = io.Copy(writer, rc)
		} else {
			_, err = io.Copy(outFile, rc)
		}

		// IMPORTANT: Close immediately for performance (enables stream reuse caching)
		rc.Close()
		outFile.Close()

		if err != nil {
			return fmt.Errorf("could not write to file %s: %w", targetPath, err)
		}
	}

	return nil
}

// ExtractFromReader writes a 7z stream to a temporary file, then extracts it.
// 7z files require seeking so cannot be streamed directly.
func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	// Create temporary file in OS-appropriate temp directory
	tempFile, err := os.CreateTemp("", "unz-*.7z")
	if err != nil {
		return fmt.Errorf("could not create temporary file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath) // Clean up temp file when done

	// Write stream to temp file
	if _, err := io.Copy(tempFile, stream); err != nil {
		tempFile.Close()
		return fmt.Errorf("could not write 7z to temporary file: %w", err)
	}
	tempFile.Close()

	// Extract from temp file
	return ExtractFile(targetDirectory, tempPath, reporter)
}
