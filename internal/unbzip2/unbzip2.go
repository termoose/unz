package unbzip2

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/cosnicolaou/pbzip2"
)

func Extract(stream io.Reader) (io.Reader, error) {
	// Use pbzip2 for parallel decompression which is significantly faster
	// pbzip2.NewReader doesn't return an error, it returns an io.Reader directly
	pbz2Reader := pbzip2.NewReader(context.Background(), stream)
	return pbz2Reader, nil
}

func ExtractToFile(targetFile string, stream io.Reader) error {
	bzip2Reader, _ := Extract(stream)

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
