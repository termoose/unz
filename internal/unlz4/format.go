package unlz4

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/format"
)

// LZ4Format implements the format.Decompressor interface for LZ4 files
type LZ4Format struct{}

var _ format.Decompressor = (*LZ4Format)(nil)

// Name returns the format name
func (f *LZ4Format) Name() string {
	return "lz4"
}

// Extensions returns the list of file extensions for LZ4 files
func (f *LZ4Format) Extensions() []string {
	return []string{".lz4"}
}

// MagicNumbers returns the magic number patterns for LZ4 files
func (f *LZ4Format) MagicNumbers() []format.MagicNumber {
	return []format.MagicNumber{
		{Bytes: []byte{0x04, 0x22, 0x4D, 0x18}, Offset: 0},
	}
}

// CanProcess checks if the given magic bytes match LZ4 format
func (f *LZ4Format) CanProcess(magic []byte) bool {
	return format.CanProcessMagic(magic, f.MagicNumbers())
}

// Decompress decompresses an LZ4 stream
func (f *LZ4Format) Decompress(stream io.Reader) (io.Reader, error) {
	return Extract(stream)
}

// DecompressToFile decompresses an LZ4 stream to a file
func (f *LZ4Format) DecompressToFile(targetFile string, stream io.Reader) error {
	return ExtractToFile(targetFile, stream)
}

// NewLZ4Format creates a new LZ4Format instance
func NewLZ4Format() *LZ4Format {
	return &LZ4Format{}
}
