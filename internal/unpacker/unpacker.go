package unpacker

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	"git.sr.ht/~birkedal/unz/internal/formats"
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

func unpackFileWithProgress(input, output string, reporter progress.Reporter) error {
	fileHandle, err := os.Open(input)
	if err != nil {
		return fmt.Errorf("could not open file %s: %w", input, err)
	}
	defer fileHandle.Close()

	var totalSize int64
	if reporter != nil {
		reporter.SetExtracting()
		reporter.SetFile(input)

		// Get file size for progress tracking
		if stat, err := fileHandle.Stat(); err == nil {
			totalSize = stat.Size()
			reporter.SetTotal(totalSize)
		}
	}

	// For files, check if the format requires seeking
	// If so, don't wrap with progress reader to preserve seeking capability
	// The progress will be tracked during extraction instead
	requiresSeek, err := detectRequiresSeek(fileHandle)
	if err != nil {
		return fmt.Errorf("failed to detect file type: %w", err)
	}

	// Only wrap with progress reader if the format doesn't require seeking
	// (compressed archives like .tar.gz, .tar.xz don't need seeking)
	var reader io.Reader = fileHandle
	if reporter != nil && !requiresSeek {
		reader = progress.NewReader(fileHandle, reporter)
	}

	return unpackStreamWithProgress(reader, output, input, true, reporter) // Files support seeking
}

func unpackHTTPWithProgress(input, output string, reporter progress.Reporter) error {
	if reporter != nil {
		reporter.SetDownloadingAndExtracting()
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

	return unpackStreamWithProgress(reader, output, input, false, reporter) // HTTP streams cannot seek
}

func isURL(input string) bool {
	u, err := url.Parse(input)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

// detectRequiresSeek checks if the file at the stream requires seeking for extraction.
// It uses the format registry to determine this automatically.
// Returns true if the format requires seeking (e.g., zip, 7z, rar, iso).
// The stream is automatically seeked back to the beginning before returning.
func detectRequiresSeek(stream io.ReadSeeker) (bool, error) {
	// Get the default registry
	registry := formats.GetDefaultRegistry()

	// Read enough bytes to detect all registered formats
	bufferSize := registry.GetRequiredBufferSize()
	buffer := make([]byte, bufferSize)
	n, err := io.ReadFull(stream, buffer)
	if err != nil && err != io.ErrUnexpectedEOF {
		return false, err
	}

	// Seek back to start before returning
	_, err = stream.Seek(0, io.SeekStart)
	if err != nil {
		return false, err
	}

	// Check if it's an archiver format (archivers can require seeking)
	if archiver := registry.DetectArchiver(buffer[:n]); archiver != nil {
		return archiver.RequiresSeek(), nil
	}

	// Decompressors don't require seeking, and if it's not detected
	// as an archiver, we assume it doesn't require seeking
	return false, nil
}
