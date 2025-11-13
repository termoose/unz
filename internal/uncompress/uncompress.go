package uncompress

import (
	"fmt"
	"io"
	"os"

	"git.sr.ht/~birkedal/unz/internal/format"
	"github.com/hotei/dcompress"
)

func Extract(stream io.Reader) (io.Reader, error) {
	// Unix compress .Z files, not supported the Go standard library
	reader, err := dcompress.NewReader(stream)
	if err != nil {
		return nil, fmt.Errorf("could not create .Z reader: %w", err)
	}
	return reader, nil
}

func ExtractToFile(targetFile string, stream io.Reader) error {
	reader, err := Extract(stream)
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

func init() {
	format.GetDefaultRegistry().RegisterFormat(
		format.NewDecompressor("compress").
			WithExtensions(".Z").
			WithMagicBytes(0x1f, 0x9d).
			WithDecompressor(Extract).
			WithDecompressToFile(ExtractToFile),
	)
}
