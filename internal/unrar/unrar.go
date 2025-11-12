package unrar

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.sr.ht/~birkedal/unz/internal/progress"
	"github.com/nwaples/rardecode/v2"
)

// ExtractFromPath extracts a RAR archive file
func ExtractFromPath(targetDirectory string, filename string, reporter progress.Reporter) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	// Open the RAR archive
	rarFile, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("could not open RAR file: %w", err)
	}
	defer rarFile.Close()

	// Get file size for progress tracking
	var totalSize int64
	if reporter != nil {
		if stat, err := rarFile.Stat(); err == nil {
			totalSize = stat.Size()
			reporter.SetTotal(totalSize)
		}
	}

	// Create RAR reader
	r, err := rardecode.NewReader(rarFile)
	if err != nil {
		return fmt.Errorf("could not create RAR reader: %w", err)
	}

	var currentProgress int64

	// Extract each file
	for {
		header, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("error reading RAR archive: %w", err)
		}

		if reporter != nil {
			reporter.SetFile(header.Name)
		}

		targetPath := filepath.Join(targetDirectory, header.Name)

		// Handle directories
		if header.IsDir {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return fmt.Errorf("could not create directory %s: %w", targetPath, err)
			}
			continue
		}

		// Ensure parent directory exists
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
		}

		// Create output file
		outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, header.Mode())
		if err != nil {
			return fmt.Errorf("could not create output file %s: %w", targetPath, err)
		}

		// Copy file contents with progress tracking
		if reporter != nil {
			writer := &progressWriter{
				writer:          outFile,
				reporter:        reporter,
				currentProgress: &currentProgress,
			}
			_, err = io.Copy(writer, r)
		} else {
			_, err = io.Copy(outFile, r)
		}

		outFile.Close()

		if err != nil {
			return fmt.Errorf("could not write to file %s: %w", targetPath, err)
		}
	}

	return nil
}

// ExtractFromReader writes a RAR stream to a temporary file, then extracts it
// RAR files require seeking so cannot be streamed directly
func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	// Create temporary file
	tempFile, err := os.CreateTemp("", "unz-*.rar")
	if err != nil {
		return fmt.Errorf("could not create temporary file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	// Write stream to temp file
	if _, err := io.Copy(tempFile, stream); err != nil {
		tempFile.Close()
		return fmt.Errorf("could not write RAR to temporary file: %w", err)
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
