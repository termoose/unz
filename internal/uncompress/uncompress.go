package uncompress

import (
	"context"
	"fmt"
	"io"
	"os"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"github.com/hotei/dcompress"
)

func init() {
	formats.RegisterFormat(
		formats.NewDecompressor("compress").
			WithExtensions(".Z").
			WithMagicBytes(0x1f, 0x9d).
			WithDecompressor(Extract).
			WithDecompressToFile(ExtractToFile),
	)
}

func Extract(_ context.Context, stream io.Reader) (io.Reader, error) {
	// Unix compress .Z files, not supported the Go standard library
	reader, err := dcompress.NewReader(stream)
	if err != nil {
		return nil, fmt.Errorf("could not create .Z reader: %w", err)
	}
	return reader, nil
}

func ExtractToFile(ctx context.Context, targetFile string, stream io.Reader) error {
	reader, err := Extract(ctx, stream)
	if err != nil {
		return err
	}

	outputFile, err := os.Create(targetFile)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetFile, err)
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, reader)
	if err != nil {
		return fmt.Errorf("failed to decompress .Z: %w", err)
	}

	return nil
}
