package unzip

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func Extract(stream io.Reader) error {
	return nil
}

func ExtractFile(targetDirectory string, filename string) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	zipReader, err := zip.OpenReader(filename)
	if err != nil {
		return fmt.Errorf("unzip extract: %w", err)
	}
	defer zipReader.Close()

	for _, zipFile := range zipReader.File {
		fileInfo := zipFile.FileInfo()
		targetPath := filepath.Join(targetDirectory, zipFile.Name)

		if fileInfo.IsDir() {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return fmt.Errorf("unzip extract: %w", err)
			}

			continue
		}

		// Ensure parent directory exists for the file
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
		}

		// Open the file in the zip archive
		srcFile, err := zipFile.Open()
		if err != nil {
			return fmt.Errorf("could not open file in zip %s: %w", zipFile.Name, err)
		}
		defer srcFile.Close()

		outputFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, fileInfo.Mode().Perm())
		if err != nil {
			srcFile.Close()
			return fmt.Errorf("could not create output file %s: %w", targetPath, err)
		}
		defer outputFile.Close()

		if _, err := io.Copy(outputFile, srcFile); err != nil {
			srcFile.Close()
			outputFile.Close()
			return fmt.Errorf("could not write to file %s: %w", targetPath, err)
		}

		srcFile.Close()
		outputFile.Close()
	}

	return nil
}
