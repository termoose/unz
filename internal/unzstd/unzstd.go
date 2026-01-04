package unzstd

import (
	"context"
	"fmt"
	"io"
	"os"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"github.com/klauspost/compress/zstd"
)

func init() {
	formats.RegisterFormat(
		formats.NewDecompressor("zstd").
			WithExtensions(".zst", ".zstd").
			WithMagicBytes(0x28, 0xB5, 0x2F, 0xFD).
			WithDecompressor(Extract).
			WithDecompressToFile(ExtractToFile),
	)
}

// Extract decompresses a zstd stream and returns a reader for the decompressed data
func Extract(_ context.Context, stream io.Reader) (io.Reader, error) {
	decoder, err := zstd.NewReader(stream)
	if err != nil {
		return nil, fmt.Errorf("could not create zstd reader: %w", err)
	}

	return decoder.IOReadCloser(), nil
}

// ExtractToFile decompresses a zstd stream and writes it to a file
func ExtractToFile(ctx context.Context, targetFile string, stream io.Reader) error {
	zstdReader, err := Extract(ctx, stream)
	if err != nil {
		return err
	}

	outputFile, err := os.Create(targetFile)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetFile, err)
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, zstdReader)
	if err != nil {
		return fmt.Errorf("failed to decompress zstd: %w", err)
	}

	return nil
}
