package unzstd

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/format"
)

// ZstdFormat implements the format.Decompressor interface for Zstandard files
type ZstdFormat struct{}

var _ format.Decompressor = (*ZstdFormat)(nil)

// Name returns the format name
func (f *ZstdFormat) Name() string {
	return "zstd"
}

// Extensions returns the list of file extensions for Zstandard files
func (f *ZstdFormat) Extensions() []string {
	return []string{".zst", ".zstd"}
}

// MagicNumbers returns the magic number patterns for Zstandard files
func (f *ZstdFormat) MagicNumbers() []format.MagicNumber {
	return []format.MagicNumber{
		{Bytes: []byte{0x28, 0xB5, 0x2F, 0xFD}, Offset: 0},
	}
}

// CanProcess checks if the given magic bytes match Zstandard format
func (f *ZstdFormat) CanProcess(magic []byte) bool {
	return format.CanProcessMagic(magic, f.MagicNumbers())
}

// Decompress decompresses a Zstandard stream
func (f *ZstdFormat) Decompress(stream io.Reader) (io.Reader, error) {
	return Extract(stream)
}

// DecompressToFile decompresses a Zstandard stream to a file
func (f *ZstdFormat) DecompressToFile(targetFile string, stream io.Reader) error {
	return ExtractToFile(targetFile, stream)
}

// NewZstdFormat creates a new ZstdFormat instance
func NewZstdFormat() *ZstdFormat {
	return &ZstdFormat{}
}
