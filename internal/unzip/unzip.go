package unzip

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

func Extract(stream io.Reader) error {
	return nil
}

// zipEntry represents a zip file entry to be extracted
type zipEntry struct {
	file *zip.File
}

// ExtractFileParallel extracts zip files in parallel using a worker pool
func ExtractFileParallel(targetDirectory string, filename string) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	zipReader, err := zip.OpenReader(filename)
	if err != nil {
		return fmt.Errorf("unzip extract: %w", err)
	}
	defer zipReader.Close()

	// Create channels for work distribution
	entryChan := make(chan zipEntry, 100)
	errChan := make(chan error, 1)

	// Use number of CPUs for worker pool
	numWorkers := runtime.NumCPU()
	var wg sync.WaitGroup

	// Start worker goroutines
	for range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for entry := range entryChan {
				if err := extractZipEntry(targetDirectory, entry.file); err != nil {
					select {
					case errChan <- err:
					default:
					}
					return
				}
			}
		}()
	}

	// Distribute work to workers
	go func() {
		defer close(entryChan)

		for _, zipFile := range zipReader.File {
			fileInfo := zipFile.FileInfo()

			// Handle directories immediately
			if fileInfo.IsDir() {
				targetPath := filepath.Join(targetDirectory, zipFile.Name)
				if err := os.MkdirAll(targetPath, 0755); err != nil {
					errChan <- fmt.Errorf("unzip extract: %w", err)
					return
				}
				continue
			}

			// Send file to worker pool
			entryChan <- zipEntry{file: zipFile}
		}
	}()

	// Wait for all workers to finish
	wg.Wait()

	// Check for errors
	select {
	case err := <-errChan:
		return err
	default:
		return nil
	}
}

// extractZipEntry extracts a single zip file entry
func extractZipEntry(targetDirectory string, zipFile *zip.File) error {
	targetPath := filepath.Join(targetDirectory, zipFile.Name)

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
	}

	// Open the file in the zip archive
	srcFile, err := zipFile.Open()
	if err != nil {
		return fmt.Errorf("could not open file in zip %s: %w", zipFile.Name, err)
	}
	defer srcFile.Close()

	outputFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, zipFile.FileInfo().Mode().Perm())
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetPath, err)
	}

	if _, err := io.Copy(outputFile, srcFile); err != nil {
		outputFile.Close()
		return fmt.Errorf("could not write to file %s: %w", targetPath, err)
	}

	if err := outputFile.Close(); err != nil {
		return fmt.Errorf("could not close output file %s: %w", targetPath, err)
	}

	return nil
}

// ExtractStream writes a ZIP stream to a temporary file, then extracts it.
// ZIP files require seeking so cannot be streamed directly.
func ExtractStream(targetDirectory string, stream io.Reader) error {
	// Create temporary file in OS-appropriate temp directory
	tempFile, err := os.CreateTemp("", "unz-*.zip")
	if err != nil {
		return fmt.Errorf("could not create temporary file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath) // Clean up temp file when done

	// Write stream to temp file
	if _, err := io.Copy(tempFile, stream); err != nil {
		tempFile.Close()
		return fmt.Errorf("could not write ZIP to temporary file: %w", err)
	}
	tempFile.Close()

	// Extract from temp file
	return ExtractFile(targetDirectory, tempPath)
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

		outputFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, fileInfo.Mode().Perm())
		if err != nil {
			srcFile.Close()
			return fmt.Errorf("could not create output file %s: %w", targetPath, err)
		}

		if _, err := io.Copy(outputFile, srcFile); err != nil {
			srcFile.Close()
			outputFile.Close()
			return fmt.Errorf("could not write to file %s: %w", targetPath, err)
		}

		if err := srcFile.Close(); err != nil {
			outputFile.Close()
			return fmt.Errorf("could not close source file %s: %w", zipFile.Name, err)
		}

		if err := outputFile.Close(); err != nil {
			return fmt.Errorf("could not close output file %s: %w", targetPath, err)
		}
	}

	return nil
}
