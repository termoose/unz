package unpacker

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	"git.sr.ht/~birkedal/unz/internal/progress"
)

func Unpack(input, output string) error {
	return UnpackWithProgress(input, output, nil)
}

// UnpackWithProgress unpacks an archive with optional progress reporting.
func UnpackWithProgress(input, output string, reporter progress.Reporter) error {
	if isURL(input) {
		return unpackHTTPWithProgress(input, output, reporter)
	}
	return unpackFileWithProgress(input, output, reporter)
}

func unpackFile(input, output string) error {
	return unpackFileWithProgress(input, output, nil)
}

func unpackFileWithProgress(input, output string, reporter progress.Reporter) error {
	fileHandle, err := os.Open(input)
	if err != nil {
		return fmt.Errorf("could not open file %s: %w", input, err)
	}
	defer fileHandle.Close()

	var totalSize int64
	if reporter != nil {
		reporter.SetOperation("Extracting")
		reporter.SetFile(input)

		// Get file size for progress tracking
		if stat, err := fileHandle.Stat(); err == nil {
			totalSize = stat.Size()
			reporter.SetTotal(totalSize)
		}
	}

	// For files, check if it's a plain ZIP that needs seeking
	// If so, don't wrap with progress reader to preserve seeking capability
	// The progress will be tracked during extraction instead
	fileType, _, err := detectFileType(fileHandle)
	if err != nil {
		return fmt.Errorf("failed to detect file type: %w", err)
	}

	// Reset file to beginning after detection
	fileHandle.Seek(0, 0)

	// Only wrap with progress reader if not a plain ZIP file
	// (compressed archives like .tar.gz, .tar.xz don't need seeking)
	var reader io.Reader = fileHandle
	if reporter != nil && fileType != FileTypeZip {
		reader = progress.NewReader(fileHandle, reporter)
	}

	return unpackStreamWithProgress(reader, output, input, true, reporter) // Files support seeking
}

func unpackHTTP(input, output string) error {
	return unpackHTTPWithProgress(input, output, nil)
}

func unpackHTTPWithProgress(input, output string, reporter progress.Reporter) error {
	if reporter != nil {
		reporter.SetOperation("Downloading")
		reporter.SetFile(input)
	}

	resp, err := http.Get(input)
	if err != nil {
		return fmt.Errorf("could not fetch URL %s: %w", input, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP request failed with status: %s", resp.Status)
	}

	// Set total size if Content-Length is available
	if reporter != nil && resp.ContentLength > 0 {
		reporter.SetTotal(resp.ContentLength)
	}

	// Wrap response body with progress reader for download tracking
	var reader io.Reader = resp.Body
	if reporter != nil {
		reader = progress.NewReader(resp.Body, reporter)
	}

	// Switch to extraction phase
	if reporter != nil {
		reporter.SetOperation("Extracting")
		reporter.SetTotal(0) // Reset total since we don't know extraction size
		reporter.SetCurrent(0)
	}

	return unpackStreamWithProgress(reader, output, input, false, reporter) // HTTP streams cannot seek
}

func isURL(input string) bool {
	u, err := url.Parse(input)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}
