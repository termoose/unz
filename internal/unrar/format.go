package unrar

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/format"
	"git.sr.ht/~birkedal/unz/internal/progress"
)

// RarFormat implements the format.Archiver interface for RAR archives
type RarFormat struct{}

var _ format.Archiver = (*RarFormat)(nil)

// Name returns the format name
func (f *RarFormat) Name() string {
	return "rar"
}

// Extensions returns the list of file extensions for RAR archives
func (f *RarFormat) Extensions() []string {
	return []string{".rar"}
}

// MagicNumbers returns the magic number patterns for RAR archives
func (f *RarFormat) MagicNumbers() []format.MagicNumber {
	return []format.MagicNumber{
		// RAR 5.0+
		{Bytes: []byte{0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x01, 0x00}, Offset: 0},
		// RAR 1.5-4.x
		{Bytes: []byte{0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x00}, Offset: 0},
	}
}

// CanProcess checks if the given magic bytes match RAR format
func (f *RarFormat) CanProcess(magic []byte) bool {
	return format.CanProcessMagic(magic, f.MagicNumbers())
}

// ExtractFile extracts a RAR archive from a file path
func (f *RarFormat) ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	return ExtractFile(targetDirectory, filename, reporter)
}

// ExtractStream extracts a RAR archive from a stream
func (f *RarFormat) ExtractStream(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	return ExtractStream(targetDirectory, stream, reporter)
}

// RequiresSeek returns whether this format requires a seekable stream
func (f *RarFormat) RequiresSeek() bool {
	return true
}

// NewRarFormat creates a new RarFormat instance
func NewRarFormat() *RarFormat {
	return &RarFormat{}
}
