package untar

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.sr.ht/~birkedal/unz/internal/progress"
)

func Extract(stream io.Reader) error {
	return nil
}

func ExtractFile(targetDirectory string, stream io.Reader) error {
	return ExtractFileWithProgress(targetDirectory, stream, nil)
}

func ExtractFileWithProgress(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	tarReader := tar.NewReader(stream)

	for {
		tarHeader, err := tarReader.Next()
		if err == io.EOF {
			break
		}

		if err != nil {
			return fmt.Errorf("untar extract: %w", err)
		}

		// Skip PAX global headers (metadata-only entries like pax_global_header)
		if tarHeader.Typeflag == tar.TypeXGlobalHeader {
			continue
		}

		fileInfo := tarHeader.FileInfo()
		targetPath := filepath.Join(targetDirectory, tarHeader.Name)

		// Report current file being extracted
		if reporter != nil {
			reporter.SetFile(tarHeader.Name)
		}

		if fileInfo.IsDir() {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return fmt.Errorf("untar extract: %w", err)
			}

			continue
		}

		// Ensure parent directory exists for the file
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
		}

		outputFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, fileInfo.Mode().Perm())
		if err != nil {
			return fmt.Errorf("could not create output file %s: %w", targetPath, err)
		}
		defer outputFile.Close()

		if _, err := io.Copy(outputFile, tarReader); err != nil {
			outputFile.Close()
			return fmt.Errorf("could not write to file %s: %w", targetPath, err)
		}

		if err := outputFile.Close(); err != nil {
			return fmt.Errorf("could not close file %s: %w", targetPath, err)
		}
	}

	return nil
}
