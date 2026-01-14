package untar

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
)

func init() {
	formats.RegisterFormat(
		formats.NewArchiver("tar").
			WithExtensions(".tar").
			WithMagicNumber([]byte("ustar"), 257).
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithRequiresSeek(false),
	)
}

// ExtractFile extracts a TAR archive from a file path
func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("could not open TAR file: %w", err)
	}
	defer file.Close()

	return ExtractFromReader(targetDirectory, file, reporter)
}

// Size threshold for parallel writes. Files smaller than this are buffered
// and written in parallel. Larger files are written directly to avoid
// excessive memory usage.
const parallelWriteThreshold = 4 * 1024 * 1024 // 4MB

func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	tarReader := tar.NewReader(stream)

	// Cache created directories to avoid redundant MkdirAll syscalls
	dirCache := NewDirectoryCache()
	dirCache.MarkCreated(targetDirectory)

	// Buffer pool for efficient memory reuse during extraction
	bufferPool := NewBufferPool(1024 * 1024) // 1MB buffers

	// Parallel writer for concurrent small file writes
	parallelWriter := NewParallelWriter(0, bufferPool) // 0 = use NumCPU
	defer parallelWriter.Close()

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
		targetPath, err := formats.ValidatePath(targetDirectory, tarHeader.Name)
		if err != nil {
			return fmt.Errorf("unsafe path in archive %q: %w", tarHeader.Name, err)
		}

		// Report current file being extracted (less frequently to reduce overhead)
		if reporter != nil {
			reporter.SetFile(tarHeader.Name)
		}

		// Ensure parent directory exists
		parentDir := filepath.Dir(targetPath)
		if !dirCache.Exists(parentDir) {
			if err := os.MkdirAll(parentDir, 0755); err != nil {
				return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
			}
			dirCache.MarkCreated(parentDir)
		}

		// Handle different file types
		switch tarHeader.Typeflag {
		case tar.TypeDir:
			// Directory
			if !dirCache.Exists(targetPath) {
				if err := os.MkdirAll(targetPath, 0755); err != nil {
					return fmt.Errorf("untar extract: %w", err)
				}
				dirCache.MarkCreated(targetPath)
			}

		case tar.TypeSymlink:
			// Symbolic link
			if err := os.Symlink(tarHeader.Linkname, targetPath); err != nil {
				// Ignore error if symlink already exists
				if !os.IsExist(err) {
					return fmt.Errorf("could not create symlink %s: %w", targetPath, err)
				}
			}

		case tar.TypeLink:
			// Hard link
			linkTarget := filepath.Join(targetDirectory, tarHeader.Linkname)
			if err := os.Link(linkTarget, targetPath); err != nil {
				return fmt.Errorf("could not create hard link %s: %w", targetPath, err)
			}

		case tar.TypeReg:
			// Check for errors from parallel writer before continuing
			if err := parallelWriter.Err(); err != nil {
				return fmt.Errorf("parallel write error: %w", err)
			}

			// Small files: buffer and write in parallel
			if tarHeader.Size <= parallelWriteThreshold {
				data := make([]byte, tarHeader.Size)
				if _, err := io.ReadFull(tarReader, data); err != nil {
					return fmt.Errorf("could not read file %s: %w", tarHeader.Name, err)
				}

				if !parallelWriter.Submit(targetPath, data, fileInfo.Mode().Perm(), tarHeader.Size) {
					return fmt.Errorf("parallel write error: %w", parallelWriter.Err())
				}
			} else {
				// Large files: write directly to avoid memory pressure
				outputFile, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, fileInfo.Mode().Perm())
				if err != nil {
					return fmt.Errorf("could not create output file %s: %w", targetPath, err)
				}

				// Preallocate file space if size is known (reduces fragmentation)
				if tarHeader.Size > 0 {
					outputFile.Truncate(tarHeader.Size)
				}

				// Get buffer from pool
				buf := bufferPool.Get()

				// Use io.CopyBuffer with our pooled buffer for optimal performance
				_, err = io.CopyBuffer(outputFile, tarReader, buf)

				// Return buffer to pool
				bufferPool.Put(buf)

				if err != nil {
					outputFile.Close()
					return fmt.Errorf("could not write to file %s: %w", targetPath, err)
				}

				if err := outputFile.Close(); err != nil {
					return fmt.Errorf("could not close file %s: %w", targetPath, err)
				}
			}

		default:
			// Skip other file types (character devices, block devices, FIFOs, etc.)
			// These are typically not needed for normal archive extraction
		}
	}

	// Wait for all parallel writes to complete
	if err := parallelWriter.Close(); err != nil {
		return fmt.Errorf("parallel write error: %w", err)
	}

	return nil
}
