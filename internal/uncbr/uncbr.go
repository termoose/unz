package uncbr

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
	"git.sr.ht/~birkedal/unz/internal/unrar"
)

func init() {
	formats.RegisterFormat(
		formats.NewArchiver("cbr").
			WithExtensions(".cbr").
			WithMagicBytes(0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x01, 0x00). // RAR 5.0+
			WithMagicBytes(0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x00).       // RAR 1.5-4.x
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithRequiresSeek(true),
	)
}

// ExtractFromReader delegates to the rar implementation.
func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	return unrar.ExtractFromReader(targetDirectory, stream, reporter)
}

// ExtractFile delegates to the rar implementation.
func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	return unrar.ExtractFile(targetDirectory, filename, reporter)
}
