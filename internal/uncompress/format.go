package uncompress

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/format"
)

// CompressFormat implements the format.Decompressor interface for Unix compress (.Z) files
type CompressFormat struct{}

var _ format.Decompressor = (*CompressFormat)(nil)

// Name returns the format name
func (f *CompressFormat) Name() string {
	return "compress"
}

// Extensions returns the list of file extensions for Unix compress files
func (f *CompressFormat) Extensions() []string {
	return []string{".Z"}
}

// MagicNumbers returns the magic number patterns for Unix compress files
func (f *CompressFormat) MagicNumbers() []format.MagicNumber {
	return []format.MagicNumber{
		{Bytes: []byte{0x1f, 0x9d}, Offset: 0},
	}
}

// CanProcess checks if the given magic bytes match Unix compress format
func (f *CompressFormat) CanProcess(magic []byte) bool {
	return format.CanProcessMagic(magic, f.MagicNumbers())
}

// Decompress decompresses a Unix compress stream
func (f *CompressFormat) Decompress(stream io.Reader) (io.Reader, error) {
	return Extract(stream)
}

// DecompressToFile decompresses a Unix compress stream to a file
func (f *CompressFormat) DecompressToFile(targetFile string, stream io.Reader) error {
	return ExtractToFile(targetFile, stream)
}

// NewCompressFormat creates a new CompressFormat instance
func NewCompressFormat() *CompressFormat {
	return &CompressFormat{}
}
