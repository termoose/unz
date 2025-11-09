package format

import (
	"bytes"
	"errors"
	"io"

	"git.sr.ht/~birkedal/unz/internal/progress"
)

// Common errors
var (
	ErrNotImplemented = errors.New("operation not implemented for this format")
)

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
	Decompress(stream io.Reader) (io.Reader, error)

	// DecompressToFile decompresses stream and writes to a file
	DecompressToFile(targetFile string, stream io.Reader) error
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

// Registry holds all registered formats
type Registry struct {
	decompressors []Decompressor
	archivers     []Archiver
}

// NewRegistry creates a new format registry
func NewRegistry() *Registry {
	return &Registry{
		decompressors: make([]Decompressor, 0),
		archivers:     make([]Archiver, 0),
	}
}

// RegisterDecompressor adds a decompressor to the registry
func (r *Registry) RegisterDecompressor(d Decompressor) {
	r.decompressors = append(r.decompressors, d)
}

// RegisterArchiver adds an archiver to the registry
func (r *Registry) RegisterArchiver(a Archiver) {
	r.archivers = append(r.archivers, a)
}

// DetectDecompressor finds the decompressor that can handle the given magic bytes
func (r *Registry) DetectDecompressor(buffer []byte) Decompressor {
	for _, d := range r.decompressors {
		if d.CanProcess(buffer) {
			return d
		}
	}
	return nil
}

// DetectArchiver finds the archiver that can handle the given magic bytes
func (r *Registry) DetectArchiver(buffer []byte) Archiver {
	for _, a := range r.archivers {
		if a.CanProcess(buffer) {
			return a
		}
	}
	return nil
}

// GetAllExtensions returns all extensions from all formats
func (r *Registry) GetAllExtensions() map[string]Format {
	result := make(map[string]Format)

	for _, d := range r.decompressors {
		for _, ext := range d.Extensions() {
			result[ext] = d
		}
	}

	for _, a := range r.archivers {
		for _, ext := range a.Extensions() {
			result[ext] = a
		}
	}

	return result
}
