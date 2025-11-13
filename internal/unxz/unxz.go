package unxz

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"git.sr.ht/~birkedal/unz/internal/format"
	"github.com/ulikunitz/xz"
)

// Extract decompresses an xz stream. It attempts to use the native xz command
// for better performance, falling back to pure Go implementation if unavailable.
func Extract(stream io.Reader) (io.Reader, error) {
	// Check if native xz command is available
	xzPath, err := exec.LookPath("xz")
	if err == nil {
		// Use native xz command for better performance
		return extractWithNative(stream, xzPath)
	}

	// Fall back to pure Go implementation
	return extractWithGo(stream)
}

// extractWithGo uses the pure Go xz implementation
func extractWithGo(stream io.Reader) (io.Reader, error) {
	xzReader, err := xz.NewReader(stream)
	if err != nil {
		return nil, fmt.Errorf("could not create xz reader: %w", err)
	}

	return xzReader, nil
}

func ExtractToFile(targetFile string, stream io.Reader) error {
	zxReader, err := Extract(stream)

	outputFile, err := os.Create(targetFile)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetFile, err)
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, zxReader)
	if err != nil {
		return fmt.Errorf("failed to decompress zx: %w", err)
	}

	return nil
}

func init() {
	format.GetDefaultRegistry().RegisterFormat(
		format.NewDecompressor("xz").
			WithExtensions(".xz").
			WithMagicBytes(0xFD, 0x37, 0x7A, 0x58, 0x5A, 0x00).
			WithDecompressor(Extract).
			WithDecompressToFile(ExtractToFile),
	)
}
