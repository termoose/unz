package unbzip2

import (
	"context"
	"fmt"
	"io"
	"os"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"github.com/cosnicolaou/pbzip2"
)

func init() {
	formats.RegisterFormat(
		formats.NewDecompressor("bzip2").
			WithExtensions(".bz2", ".bzip2", ".tbz2").
			WithMagicBytes(0x42, 0x5a, 0x68).
			WithDecompressor(Extract).
			WithDecompressToFile(ExtractToFile),
	)
}

func Extract(ctx context.Context, stream io.Reader) (io.Reader, error) {
	// Use pbzip2 for parallel decompression which is significantly faster
	// pbzip2.NewReader doesn't return an error, it returns an io.Reader directly
	pbz2Reader := pbzip2.NewReader(ctx, stream)
	return pbz2Reader, nil
}

func ExtractToFile(ctx context.Context, targetFile string, stream io.Reader) error {
	bzip2Reader, err := Extract(ctx, stream)
	if err != nil {
		return err
	}

	outputFile, err := os.Create(targetFile)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetFile, err)
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, bzip2Reader)
	if err != nil {
		return fmt.Errorf("failed to decompress bzip2: %w", err)
	}

	return nil
}
