package unbzip2

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/format"
)

// Bzip2Format implements the format.Decompressor interface for bzip2 files
type Bzip2Format struct{}

var _ format.Decompressor = (*Bzip2Format)(nil)

// Name returns the format name
func (f *Bzip2Format) Name() string {
	return "bzip2"
}

// Extensions returns the list of file extensions for bzip2 files
func (f *Bzip2Format) Extensions() []string {
	return []string{".bz2", ".bzip2"}
}

// MagicNumbers returns the magic number patterns for bzip2 files
func (f *Bzip2Format) MagicNumbers() []format.MagicNumber {
	return []format.MagicNumber{
		{Bytes: []byte{0x42, 0x5a, 0x68}, Offset: 0}, // BZh
	}
}

// CanProcess checks if the given magic bytes match bzip2 format
func (f *Bzip2Format) CanProcess(magic []byte) bool {
	return format.CanProcessMagic(magic, f.MagicNumbers())
}

// Decompress decompresses a bzip2 stream
func (f *Bzip2Format) Decompress(stream io.Reader) (io.Reader, error) {
	return Extract(stream)
}

// DecompressToFile decompresses a bzip2 stream to a file
func (f *Bzip2Format) DecompressToFile(targetFile string, stream io.Reader) error {
	return ExtractToFile(targetFile, stream)
}

// NewBzip2Format creates a new Bzip2Format instance
func NewBzip2Format() *Bzip2Format {
	return &Bzip2Format{}
}
