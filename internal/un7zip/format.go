package un7zip

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/format"
	"git.sr.ht/~birkedal/unz/internal/progress"
)

// SevenZipFormat implements the format.Archiver interface for 7z archives
type SevenZipFormat struct{}

var _ format.Archiver = (*SevenZipFormat)(nil)

// Name returns the format name
func (f *SevenZipFormat) Name() string {
	return "7z"
}

// Extensions returns the list of file extensions for 7z archives
func (f *SevenZipFormat) Extensions() []string {
	return []string{".7z"}
}

// MagicNumbers returns the magic number patterns for 7z archives
func (f *SevenZipFormat) MagicNumbers() []format.MagicNumber {
	return []format.MagicNumber{
		{Bytes: []byte{0x37, 0x7A, 0xBC, 0xAF, 0x27, 0x1C}, Offset: 0},
	}
}

// CanProcess checks if the given magic bytes match 7z format
func (f *SevenZipFormat) CanProcess(magic []byte) bool {
	return format.CanProcessMagic(magic, f.MagicNumbers())
}

// ExtractFile extracts a 7z archive from a file path
func (f *SevenZipFormat) ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	return ExtractFile(targetDirectory, filename, reporter)
}

// ExtractStream extracts a 7z archive from a stream
func (f *SevenZipFormat) ExtractStream(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	return ExtractStream(targetDirectory, stream, reporter)
}

// RequiresSeek returns whether this format requires a seekable stream
func (f *SevenZipFormat) RequiresSeek() bool {
	return true
}

// NewSevenZipFormat creates a new SevenZipFormat instance
func NewSevenZipFormat() *SevenZipFormat {
	return &SevenZipFormat{}
}
