package unzstd

import (
	"fmt"
	"io"
	"os"

	"git.sr.ht/~birkedal/unz/internal/format"
	"github.com/klauspost/compress/zstd"
)

// Extract decompresses a zstd stream and returns a reader for the decompressed data
func Extract(stream io.Reader) (io.Reader, error) {
	decoder, err := zstd.NewReader(stream)
	if err != nil {
		return nil, fmt.Errorf("could not create zstd reader: %w", err)
	}

	return decoder.IOReadCloser(), nil
}

// ExtractToFile decompresses a zstd stream and writes it to a file
func ExtractToFile(targetFile string, stream io.Reader) error {
	zstdReader, err := Extract(stream)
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

func init() {
	format.GetDefaultRegistry().RegisterFormat(
		format.NewDecompressor("zstd").
			WithExtensions(".zst", ".zstd").
			WithMagicBytes(0x28, 0xB5, 0x2F, 0xFD).
			WithDecompressor(Extract).
			WithDecompressToFile(ExtractToFile),
	)
}
