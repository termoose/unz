package unar

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
	"github.com/blakesmith/ar"
)

func init() {
	formats.RegisterFormat(
		formats.NewArchiver("ar").
			WithExtensions(".ar", ".a", ".lib").
			WithMagicNumber([]byte("!<arch>\n"), 0).
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithRequiresSeek(false),
	)
}

// ExtractFile extracts an ar archive from a file path
func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("could not open ar file: %w", err)
	}
	defer file.Close()

	return ExtractFromReader(targetDirectory, file, reporter)
}

// ExtractFromReader extracts an ar archive from a stream
func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	arReader := ar.NewReader(stream)

	for {
		header, err := arReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("error reading ar archive: %w", err)
		}

		// Validate and construct target path
		targetPath, err := formats.ValidatePath(targetDirectory, header.Name)
		if err != nil {
			return fmt.Errorf("unsafe path in archive %q: %w", header.Name, err)
		}

		// Report current file being extracted
		if reporter != nil {
			reporter.SetFile(header.Name)
		}

		// Ensure parent directory exists
		parentDir := filepath.Dir(targetPath)
		if err := os.MkdirAll(parentDir, 0755); err != nil {
			return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
		}

		// Create output file with the mode from the header
		mode := os.FileMode(header.Mode) & os.ModePerm
		if mode == 0 {
			mode = 0644 // Default to readable file if mode is not set
		}

		outFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
		if err != nil {
			return fmt.Errorf("could not create output file %s: %w", targetPath, err)
		}

		// Copy file contents
		_, err = io.Copy(outFile, arReader)
		outFile.Close()

		if err != nil {
			return fmt.Errorf("could not write to file %s: %w", targetPath, err)
		}
	}

	return nil
}
