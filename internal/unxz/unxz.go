package unxz

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"github.com/ulikunitz/xz"
)

func init() {
	formats.RegisterFormat(
		formats.NewDecompressor("xz").
			WithExtensions(".xz", ".txz").
			WithMagicBytes(0xFD, 0x37, 0x7A, 0x58, 0x5A, 0x00).
			WithDecompressor(Extract).
			WithDecompressToFile(ExtractToFile),
	)
}

// Extract decompresses an xz stream. It attempts to use the native xz command
// for better performance, falling back to pure Go implementation if unavailable.
func Extract(_ context.Context, stream io.Reader) (io.Reader, error) {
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

func ExtractToFile(ctx context.Context, targetFile string, stream io.Reader) error {
	xzReader, err := Extract(ctx, stream)
	if err != nil {
		return err
	}

	outputFile, err := os.Create(targetFile)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetFile, err)
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, xzReader)
	if err != nil {
		return fmt.Errorf("failed to decompress xz: %w", err)
	}

	return nil
}
