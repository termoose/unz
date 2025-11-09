package unzip

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/format"
	"git.sr.ht/~birkedal/unz/internal/progress"
)

// ZipFormat implements the format.Archiver interface for ZIP archives
type ZipFormat struct{}

var _ format.Archiver = (*ZipFormat)(nil)

// Name returns the format name
func (f *ZipFormat) Name() string {
	return "zip"
}

// Extensions returns the list of file extensions for ZIP archives
func (f *ZipFormat) Extensions() []string {
	return []string{".zip"}
}

// MagicNumbers returns the magic number patterns for ZIP archives
func (f *ZipFormat) MagicNumbers() []format.MagicNumber {
	return []format.MagicNumber{
		{Bytes: []byte{0x50, 0x4B, 0x03, 0x04}, Offset: 0}, // PK\x03\x04
		{Bytes: []byte{0x50, 0x4B, 0x05, 0x06}, Offset: 0}, // Empty ZIP: PK\x05\x06
	}
}

// CanProcess checks if the given magic bytes match ZIP format
func (f *ZipFormat) CanProcess(magic []byte) bool {
	return format.CanProcessMagic(magic, f.MagicNumbers())
}

// ExtractFile extracts a ZIP archive from a file path
func (f *ZipFormat) ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	// The current implementation doesn't support progress reporting
	// This could be enhanced in the future
	return ExtractFile(targetDirectory, filename)
}

// ExtractStream extracts a ZIP archive from a stream
func (f *ZipFormat) ExtractStream(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	// The current implementation doesn't support progress reporting
	// This could be enhanced in the future
	return ExtractStream(targetDirectory, stream)
}

// RequiresSeek returns whether this format requires a seekable stream
func (f *ZipFormat) RequiresSeek() bool {
	return true
}

// NewZipFormat creates a new ZipFormat instance
func NewZipFormat() *ZipFormat {
	return &ZipFormat{}
}
