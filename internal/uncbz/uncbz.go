package uncbz

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
	"git.sr.ht/~birkedal/unz/internal/unzip"
)

func init() {
	formats.RegisterFormat(
		formats.NewArchiver("cbz").
			WithExtensions(".cbz").
			WithMagicBytes(0x50, 0x4B, 0x03, 0x04). // PK\x03\x04
			WithMagicBytes(0x50, 0x4B, 0x05, 0x06). // Empty ZIP
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithRequiresSeek(true),
	)
}

// ExtractFromReader delegates to the zip implementation.
func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	return unzip.ExtractFromReader(targetDirectory, stream, reporter)
}

// ExtractFile delegates to the zip implementation.
func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	return unzip.ExtractFile(targetDirectory, filename, reporter)
}
