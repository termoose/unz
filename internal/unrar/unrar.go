package unrar

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
	"github.com/nwaples/rardecode/v2"
)

func init() {
	formats.RegisterFormat(
		formats.NewArchiver("rar").
			WithExtensions(".rar", ".cbr").
			WithMagicBytes(0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x01, 0x00). // RAR 5.0+
			WithMagicBytes(0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x00).       // RAR 1.5-4.x
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithRequiresSeek(true),
	)
}

// ExtractFile extracts a RAR archive file
func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	// Open the RAR archive to calculate total uncompressed size
	if reporter != nil {
		totalSize, err := calculateRarTotalSize(filename)
		if err != nil {
			return err
		}
		reporter.SetTotal(totalSize)
	}

	// Open the RAR archive again for extraction
	rarFile, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("could not open RAR file: %w", err)
	}
	defer rarFile.Close()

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

		targetPath, err := formats.ValidatePath(targetDirectory, header.Name)
		if err != nil {
			return fmt.Errorf("unsafe path in archive %q: %w", header.Name, err)
		}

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
			// Use the common progress writer
			writer := progress.NewWriter(outFile, reporter, &currentProgress)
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

// calculateRarTotalSize opens a RAR file and sums up the uncompressed sizes
func calculateRarTotalSize(filename string) (int64, error) {
	rarFile, err := os.Open(filename)
	if err != nil {
		return 0, fmt.Errorf("could not open RAR file: %w", err)
	}
	defer rarFile.Close()

	r, err := rardecode.NewReader(rarFile)
	if err != nil {
		return 0, fmt.Errorf("could not create RAR reader: %w", err)
	}

	var totalSize int64
	for {
		header, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, fmt.Errorf("error reading RAR archive: %w", err)
		}
		if !header.UnKnownSize {
			totalSize += header.UnPackedSize
		}
	}

	return totalSize, nil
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
	return ExtractFile(targetDirectory, tempPath, reporter)
}
