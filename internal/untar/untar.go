package untar

import (
	"archive/tar"
	"bytes"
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

// tarEntry represents a tar file entry with its data buffered in memory
type tarEntry struct {
	header *tar.Header
	data   []byte
}

// ExtractFileParallel extracts tar entries in parallel by buffering file data
// and writing files concurrently using a worker pool
func ExtractFileParallel(targetDirectory string, stream io.Reader) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	tarReader := tar.NewReader(stream)

	// Create a channel for tar entries and error channel
	entryChan := make(chan tarEntry, 100)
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
				if err := writeEntry(targetDirectory, entry); err != nil {
					select {
					case errChan <- err:
					default:
					}
					return
				}
			}
		}()
	}

	// Read tar entries and send to workers
	go func() {
		defer close(entryChan)

		for {
			tarHeader, err := tarReader.Next()
			if err == io.EOF {
				break
			}

			if err != nil {
				errChan <- fmt.Errorf("untar extract: %w", err)
				return
			}

			// Skip PAX global headers
			if tarHeader.Typeflag == tar.TypeXGlobalHeader {
				continue
			}

			// Handle directories immediately (no need to parallelize)
			if tarHeader.FileInfo().IsDir() {
				targetPath := filepath.Join(targetDirectory, tarHeader.Name)
				if err := os.MkdirAll(targetPath, 0755); err != nil {
					errChan <- fmt.Errorf("untar extract: %w", err)
					return
				}
				continue
			}

			// Buffer file data in memory
			var buf bytes.Buffer
			if _, err := io.Copy(&buf, tarReader); err != nil {
				errChan <- fmt.Errorf("could not buffer file data: %w", err)
				return
			}

			// Send entry to worker pool
			entryChan <- tarEntry{
				header: tarHeader,
				data:   buf.Bytes(),
			}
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

// writeEntry writes a single tar entry to disk
func writeEntry(targetDirectory string, entry tarEntry) error {
	targetPath := filepath.Join(targetDirectory, entry.header.Name)

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
	}

	// Write file
	outputFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, entry.header.FileInfo().Mode().Perm())
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", targetPath, err)
	}

	if _, err := outputFile.Write(entry.data); err != nil {
		outputFile.Close()
		return fmt.Errorf("could not write to file %s: %w", targetPath, err)
	}

	if err := outputFile.Close(); err != nil {
		return fmt.Errorf("could not close file %s: %w", targetPath, err)
	}

	return nil
}

func ExtractFile(targetDirectory string, stream io.Reader) error {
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
