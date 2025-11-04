package unbzip2

import (
	"compress/bzip2"
	"context"
	"fmt"
	"io"
	"os"

	"github.com/cosnicolaou/pbzip2"
)

func Extract(stream io.Reader) (io.Reader, error) {
	return bzip2.NewReader(stream), nil
}

func ExtractParallel(stream io.Reader) (io.Reader, error) {
	return pbzip2.NewReader(context.Background(), stream), nil
}

func ExtractFile(targetFile string, stream io.Reader) error {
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
