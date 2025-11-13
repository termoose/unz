package unlz4

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"git.sr.ht/~birkedal/unz/internal/format"
	"github.com/pierrec/lz4/v4"
)

// Extract decompresses an lz4 stream and returns a reader for the decompressed data
// Buffers the entire output to avoid stream rewinding issues after file type detection
func Extract(stream io.Reader) (io.Reader, error) {
	lz4Reader := lz4.NewReader(stream)

	// Buffer the entire decompressed output to avoid issues with MultiReader
	// after magic number detection
	var buf bytes.Buffer
	_, err := io.Copy(&buf, lz4Reader)
	if err != nil {
		return nil, fmt.Errorf("could not decompress lz4: %w", err)
	}

	return bytes.NewReader(buf.Bytes()), nil
}

// ExtractToFile decompresses an lz4 stream and writes it to a file
func ExtractToFile(targetFile string, stream io.Reader) error {
	lz4Reader, err := Extract(stream)
	if err != nil {
		return err
	}

	outputFile, err := os.Create(targetFile)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetFile, err)
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, lz4Reader)
	if err != nil {
		return fmt.Errorf("failed to decompress lz4: %w", err)
	}

	return nil
}

func init() {
	format.GetDefaultRegistry().RegisterFormat(
		format.NewDecompressor("lz4").
			WithExtensions(".lz4").
			WithMagicBytes(0x04, 0x22, 0x4D, 0x18).
			WithDecompressor(Extract).
			WithDecompressToFile(ExtractToFile),
	)
}
