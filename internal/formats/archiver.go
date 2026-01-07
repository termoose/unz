package formats

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/progress"
)

// archiver is a generic implementation of the Archiver interface
// that delegates to provided functions
type archiver struct {
	formatBase
	extractFile   func(string, string, progress.Reporter) error
	extractStream func(string, io.Reader, progress.Reporter) error
	requiresSeek  bool
}

// Ensure archiver implements Archiver
var _ Archiver = (*archiver)(nil)

func (a *archiver) ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	if a.extractFile == nil {
		return ErrNotImplemented
	}
	return a.extractFile(targetDirectory, filename, reporter)
}

func (a *archiver) ExtractStream(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	return a.extractStream(targetDirectory, stream, reporter)
}

func (a *archiver) RequiresSeek() bool {
	return a.requiresSeek
}

// NewArchiver creates a new Archiver with builder methods
func NewArchiver(name string) *archiver {
	return &archiver{
		formatBase: formatBase{
			name: name,
		},
	}
}

// WithExtensions sets the file extensions for this archiver
func (a *archiver) WithExtensions(extensions ...string) *archiver {
	a.extensions = extensions
	return a
}

// WithMagicBytes adds a magic number at offset 0
func (a *archiver) WithMagicBytes(bytes ...byte) *archiver {
	a.magicNumbers = append(a.magicNumbers, MagicNumber{Bytes: bytes, Offset: 0})
	return a
}

// WithMagicNumber adds a magic number at a specific offset
func (a *archiver) WithMagicNumber(bytes []byte, offset int) *archiver {
	a.magicNumbers = append(a.magicNumbers, MagicNumber{Bytes: bytes, Offset: offset})
	return a
}

// WithExtractFile sets the file extraction function
func (a *archiver) WithExtractFile(fn func(string, string, progress.Reporter) error) *archiver {
	a.extractFile = fn
	return a
}

// WithExtractStream sets the stream extraction function
func (a *archiver) WithExtractStream(fn func(string, io.Reader, progress.Reporter) error) *archiver {
	a.extractStream = fn
	return a
}

// WithRequiresSeek sets whether this archiver requires seekable input
func (a *archiver) WithRequiresSeek(requiresSeek bool) *archiver {
	a.requiresSeek = requiresSeek
	return a
}
