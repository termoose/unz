package ungzip

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"

	"git.sr.ht/~birkedal/unz/internal/formats"
)

func init() {
	formats.RegisterFormat(
		formats.NewDecompressor("gzip").
			WithExtensions(".gz", ".gzip", ".tgz").
			WithMagicBytes(0x1f, 0x8b).
			WithDecompressor(Extract).
			WithDecompressToFile(ExtractToFile),
	)
}

func Extract(_ context.Context, stream io.Reader) (io.Reader, error) {
	// Use standard gzip for decompression
	// Note: We tried pgzip (parallel gzip) but it had issues with certain streams
	// (e.g., small files, HTTP streams) returning premature EOF errors
	gzipReader, err := gzip.NewReader(stream)
	if err != nil {
		return nil, fmt.Errorf("could not create gzip reader: %w", err)
	}

	return gzipReader, nil
}

func ExtractToFile(ctx context.Context, targetFile string, stream io.Reader) error {
	gzipReader, err := Extract(ctx, stream)

	outputFile, err := os.Create(targetFile)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetFile, err)
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, gzipReader)
	if err != nil {
		return fmt.Errorf("failed to decompress gzip: %w", err)
	}

	return nil
}
