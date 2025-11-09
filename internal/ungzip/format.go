package ungzip

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/format"
)

// GzipFormat implements the format.Decompressor interface for gzip files
type GzipFormat struct{}

var _ format.Decompressor = (*GzipFormat)(nil)

// Name returns the format name
func (f *GzipFormat) Name() string {
	return "gzip"
}

// Extensions returns the list of file extensions for gzip files
func (f *GzipFormat) Extensions() []string {
	return []string{".gz", ".gzip"}
}

// MagicNumbers returns the magic number patterns for gzip files
func (f *GzipFormat) MagicNumbers() []format.MagicNumber {
	return []format.MagicNumber{
		{Bytes: []byte{0x1f, 0x8b}, Offset: 0},
	}
}

// CanProcess checks if the given magic bytes match gzip format
func (f *GzipFormat) CanProcess(magic []byte) bool {
	return format.CanProcessMagic(magic, f.MagicNumbers())
}

// Decompress decompresses a gzip stream
func (f *GzipFormat) Decompress(stream io.Reader) (io.Reader, error) {
	return Extract(stream)
}

// DecompressToFile decompresses a gzip stream to a file
func (f *GzipFormat) DecompressToFile(targetFile string, stream io.Reader) error {
	return ExtractToFile(targetFile, stream)
}

// NewGzipFormat creates a new GzipFormat instance
func NewGzipFormat() *GzipFormat {
	return &GzipFormat{}
}
