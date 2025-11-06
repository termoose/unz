package ungzip

import (
	"fmt"
	"io"
	"os"

	"github.com/klauspost/pgzip"
)

func Extract(stream io.Reader) (io.Reader, error) {
	// Use pgzip for parallel decompression which is significantly faster
	gzipReader, err := pgzip.NewReader(stream)
	if err != nil {
		return nil, fmt.Errorf("could not create gzip reader: %w", err)
	}

	return gzipReader, nil
}

func ExtractFile(targetFile string, stream io.Reader) error {
	gzipReader, err := Extract(stream)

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
