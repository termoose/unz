package unxz

import (
	"fmt"
	"io"
	"os"

	"github.com/ulikunitz/xz"
)

func Extract(stream io.Reader) (io.Reader, error) {
	xzReader, err := xz.NewReader(stream)
	if err != nil {
		return nil, fmt.Errorf("could not create zx reader: %w", err)
	}

	return xzReader, nil
}

func ExtractFile(targetFile string, stream io.Reader) error {
	zxReader, err := Extract(stream)

	outputFile, err := os.Create(targetFile)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetFile, err)
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, zxReader)
	if err != nil {
		return fmt.Errorf("failed to decompress zx: %w", err)
	}

	return nil
}
