package untar

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func Extract(stream io.Reader) error {
	return nil
}

func ExtractFile(targetDirectory string, stream io.Reader) error {
	tarReader := tar.NewReader(stream)

	for {
		tarHeader, err := tarReader.Next()
		if err == io.EOF {
			break
		}

		if err != nil {
			return fmt.Errorf("untar extract: %w", err)
		}

		fileInfo := tarHeader.FileInfo()
		targetPath := filepath.Join(targetDirectory, tarHeader.Name)

		if fileInfo.IsDir() {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return fmt.Errorf("untar extract: %w", err)
			}

			continue
		}

		outputFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, fileInfo.Mode().Perm())
		if err != nil {
			return fmt.Errorf("could not create output file %s: %w", targetPath, err)
		}
		defer outputFile.Close()

		if _, err := io.Copy(outputFile, tarReader); err != nil {
			return fmt.Errorf("could not write to file %s: %w", targetPath, err)
		}
	}

	return nil
}
