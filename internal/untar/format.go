package untar

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/format"
	"git.sr.ht/~birkedal/unz/internal/progress"
)

// TarFormat implements the format.Archiver interface for tar archives
type TarFormat struct{}

var _ format.Archiver = (*TarFormat)(nil)

// Name returns the format name
func (f *TarFormat) Name() string {
	return "tar"
}

// Extensions returns the list of file extensions for tar archives
func (f *TarFormat) Extensions() []string {
	return []string{".tar"}
}

// MagicNumbers returns the magic number patterns for tar archives
func (f *TarFormat) MagicNumbers() []format.MagicNumber {
	return []format.MagicNumber{
		// tar has "ustar" at offset 257
		{Bytes: []byte("ustar"), Offset: 257},
	}
}

// CanProcess checks if the given magic bytes match tar format
func (f *TarFormat) CanProcess(magic []byte) bool {
	return format.CanProcessMagic(magic, f.MagicNumbers())
}

// ExtractFile extracts a tar archive from a file path
func (f *TarFormat) ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	// For tar, we don't have a file-based extraction function
	// We need to open the file and use ExtractStream
	// This will be handled by the caller
	return format.ErrNotImplemented
}

// ExtractStream extracts a tar archive from a stream
func (f *TarFormat) ExtractStream(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	return ExtractStreamWithProgress(targetDirectory, stream, reporter)
}

// RequiresSeek returns whether this format requires a seekable stream
func (f *TarFormat) RequiresSeek() bool {
	return false
}

// NewTarFormat creates a new TarFormat instance
func NewTarFormat() *TarFormat {
	return &TarFormat{}
}
