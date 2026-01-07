package formats

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"

	"git.sr.ht/~birkedal/unz/internal/progress"
)

// Common errors
var (
	ErrNotImplemented = errors.New("operation not implemented for this format")
	ErrPathTraversal  = errors.New("archive contains path traversal")
)

// ValidatePath checks if a file path from an archive is safe to extract.
// It returns an error if the path attempts directory traversal.
func ValidatePath(targetDirectory, filePath string) (string, error) {
	// Clean the path to resolve any . or .. components
	cleanPath := filepath.Clean(filePath)

	// Check for absolute paths
	if filepath.IsAbs(cleanPath) {
		return "", ErrPathTraversal
	}

	// Check for path traversal attempts
	if strings.HasPrefix(cleanPath, "..") || strings.Contains(cleanPath, string(filepath.Separator)+"..") {
		return "", ErrPathTraversal
	}

	// Join with target directory and verify the result is still within target
	fullPath := filepath.Join(targetDirectory, cleanPath)
	absTarget, err := filepath.Abs(targetDirectory)
	if err != nil {
		return "", err
	}
	absPath, err := filepath.Abs(fullPath)
	if err != nil {
		return "", err
	}

	// Ensure the final path is within the target directory
	if !strings.HasPrefix(absPath, absTarget+string(filepath.Separator)) && absPath != absTarget {
		return "", ErrPathTraversal
	}

	return fullPath, nil
}

// CanProcessMagic checks if magic bytes match any of the given magic numbers.
// Please use this standard implementation in your CanProcess method if you just rely on magic numbers
// to identify formats. If not, implement your own logic!
func CanProcessMagic(magic []byte, magicNumbers []MagicNumber) bool {
	for _, mn := range magicNumbers {
		if len(magic) >= mn.Offset+len(mn.Bytes) {
			if bytes.Equal(magic[mn.Offset:mn.Offset+len(mn.Bytes)], mn.Bytes) {
				return true
			}
		}
	}
	return false
}

// Format represents a file format that can be detected and processed
type Format interface {
	// Name returns the human-readable name of the format (e.g., "gzip", "tar")
	Name() string

	// Extensions returns the list of file extensions for this format (e.g., [".gz", ".gzip"])
	Extensions() []string

	// MagicNumbers returns the magic bytes and their offset for format detection
	// Returns: magic bytes, offset from start of file
	MagicNumbers() []MagicNumber

	// CanProcess returns true if this format can process the detected file type
	CanProcess(magic []byte) bool
}

// MagicNumber represents magic bytes used for format detection
type MagicNumber struct {
	Bytes  []byte // The magic bytes to match
	Offset int    // Offset from start of file (0 for most formats, 257 for tar)
}

// Decompressor is a format that decompresses data into another stream
// (e.g., gzip, bzip2, xz, lz4, zstd)
type Decompressor interface {
	Format

	// Decompress returns a reader for the decompressed data
	Decompress(ctx context.Context, stream io.Reader) (io.Reader, error)

	// DecompressToFile decompresses stream and writes to a file
	DecompressToFile(ctx context.Context, targetFile string, stream io.Reader) error
}

// Archiver is a format that extracts files from an archive to disk
// (e.g., tar, zip, 7z, rar)
type Archiver interface {
	Format

	// ExtractFile extracts an archive from a file path
	ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error

	// ExtractStream extracts an archive from a stream
	// For formats that require seeking, this may write to a temp file first
	ExtractStream(targetDirectory string, stream io.Reader, reporter progress.Reporter) error

	// RequiresSeek returns true if the format needs seekable input
	RequiresSeek() bool
}

// formatBase implements the Format interface methods
// It can be embedded in other types to provide common functionality
type formatBase struct {
	name         string
	extensions   []string
	magicNumbers []MagicNumber
}

func (f *formatBase) Name() string {
	return f.name
}

func (f *formatBase) Extensions() []string {
	return f.extensions
}

func (f *formatBase) MagicNumbers() []MagicNumber {
	return f.magicNumbers
}

func (f *formatBase) CanProcess(magic []byte) bool {
	return CanProcessMagic(magic, f.magicNumbers)
}
