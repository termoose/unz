package un7zip

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.sr.ht/~birkedal/unz/internal/progress"
	"github.com/bodgit/sevenzip"
)

// ExtractFromPath extracts a 7z archive file using the bodgit/sevenzip library.
func ExtractFromPath(targetDirectory string, filename string, reporter progress.Reporter) error {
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

		targetPath := filepath.Join(targetDirectory, f.Name)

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
		var written int64
		if reporter != nil {
			// Use a custom writer that updates progress
			writer := &progressWriter{
				writer:          outFile,
				reporter:        reporter,
				currentProgress: &currentProgress,
			}
			written, err = io.Copy(writer, rc)
		} else {
			written, err = io.Copy(outFile, rc)
		}

		// IMPORTANT: Close immediately for performance (enables stream reuse caching)
		rc.Close()
		outFile.Close()

		if err != nil {
			return fmt.Errorf("could not write to file %s: %w", targetPath, err)
		}

		// Update progress if not using progressWriter
		if reporter != nil {
			currentProgress += written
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
	return ExtractFromPath(targetDirectory, tempPath, reporter)
}

// progressWriter wraps an io.Writer and updates progress as data is written
type progressWriter struct {
	writer          io.Writer
	reporter        progress.Reporter
	currentProgress *int64
}

func (pw *progressWriter) Write(p []byte) (n int, err error) {
	n, err = pw.writer.Write(p)
	if n > 0 {
		*pw.currentProgress += int64(n)
		pw.reporter.SetCurrent(*pw.currentProgress)
	}
	return n, err
}
