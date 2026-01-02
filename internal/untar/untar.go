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
			WithShouldCreateSubdirFile(ShouldCreateSubdirFile).
			WithShouldCreateSubdirStream(ShouldCreateSubdirStream).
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

// ShouldCreateSubdirFile checks if extraction should create a subdirectory
// by inspecting the TAR file. Returns true if the archive has multiple
// top-level items.
func ShouldCreateSubdirFile(filename string) (bool, error) {
	file, err := os.Open(filename)
	if err != nil {
		return false, fmt.Errorf("could not open TAR file: %w", err)
	}
	defer file.Close()

	return ShouldCreateSubdirStream(file)
}

// getTopLevelItem extracts the top-level directory or file name from a path
func getTopLevelItem(path string) string {
	// Clean the path
	cleaned := filepath.Clean(path)

	// Handle paths with multiple separators
	if cleaned == "." || cleaned == "/" {
		return ""
	}

	// Get first component
	for len(cleaned) > 0 && cleaned[0] == '/' {
		cleaned = cleaned[1:]
	}

	if cleaned == "" {
		return ""
	}

	// Find first separator
	idx := 0
	for idx < len(cleaned) && cleaned[idx] != filepath.Separator && cleaned[idx] != '/' {
		idx++
	}

	if idx == 0 {
		return ""
	}

	return cleaned[:idx]
}

// ShouldCreateSubdirStream checks if extraction should create a subdirectory
// by inspecting the TAR stream headers. Returns true if the archive has multiple
// top-level items. Uses early-exit optimization for performance.
func ShouldCreateSubdirStream(stream io.Reader) (bool, error) {
	tarReader := tar.NewReader(stream)
	topLevelMap := make(map[string]bool)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return false, fmt.Errorf("error reading tar header: %w", err)
		}

		// Skip PAX global headers
		if header.Typeflag == tar.TypeXGlobalHeader {
			continue
		}

		topLevel := getTopLevelItem(header.Name)
		if topLevel != "" {
			topLevelMap[topLevel] = true

			// Early exit optimization: if we found more than 1 top-level item,
			// we know we need a subdirectory
			if len(topLevelMap) > 1 {
				return true, nil
			}
		}

		// Skip file content - only read headers for performance
		// This is critical for streaming performance
		if header.Typeflag == tar.TypeReg || header.Typeflag == tar.TypeRegA {
			_, err := io.Copy(io.Discard, tarReader)
			if err != nil {
				return false, fmt.Errorf("error skipping tar file content: %w", err)
			}
		}
	}

	// If we have 0 or 1 top-level items, we don't need a subdirectory
	return len(topLevelMap) > 1, nil
}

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
			// Regular file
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

		default:
			// Skip other file types (character devices, block devices, FIFOs, etc.)
			// These are typically not needed for normal archive extraction
		}
	}

	return nil
}
