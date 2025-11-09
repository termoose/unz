package unxz

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/format"
)

// XZFormat implements the format.Decompressor interface for XZ files
type XZFormat struct{}

var _ format.Decompressor = (*XZFormat)(nil)

// Name returns the format name
func (f *XZFormat) Name() string {
	return "xz"
}

// Extensions returns the list of file extensions for XZ files
func (f *XZFormat) Extensions() []string {
	return []string{".xz"}
}

// MagicNumbers returns the magic number patterns for XZ files
func (f *XZFormat) MagicNumbers() []format.MagicNumber {
	return []format.MagicNumber{
		{Bytes: []byte{0xFD, 0x37, 0x7A, 0x58, 0x5A, 0x00}, Offset: 0},
	}
}

// CanProcess checks if the given magic bytes match XZ format
func (f *XZFormat) CanProcess(magic []byte) bool {
	return format.CanProcessMagic(magic, f.MagicNumbers())
}

// Decompress decompresses an XZ stream
func (f *XZFormat) Decompress(stream io.Reader) (io.Reader, error) {
	return Extract(stream)
}

// DecompressToFile decompresses an XZ stream to a file
func (f *XZFormat) DecompressToFile(targetFile string, stream io.Reader) error {
	return ExtractToFile(targetFile, stream)
}

// NewXZFormat creates a new XZFormat instance
func NewXZFormat() *XZFormat {
	return &XZFormat{}
}
