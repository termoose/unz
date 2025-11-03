package unpacker

import (
	"fmt"
	"io"
	"os"

	"git.sr.ht/~birkedal/pux/internal/unbzip2"
	"git.sr.ht/~birkedal/pux/internal/uncompress"
	"git.sr.ht/~birkedal/pux/internal/ungzip"
	"git.sr.ht/~birkedal/pux/internal/untar"
	"git.sr.ht/~birkedal/pux/internal/unxz"
)

type Extractor interface {
	Extract(io.Reader)
	ExtractFile(string, io.Reader)
}

func Unpack(input, output string) error {
	fileHandle, err := os.Open(input)
	if err != nil {
		return fmt.Errorf("could not open file %s: %w", input, err)
	}
	defer fileHandle.Close()

	return unpackStream(fileHandle, output)
}

// unpackStream recursively detects and unpacks a stream based on magic numbers
func unpackStream(stream io.Reader, output string) error {
	fileType, reader, err := detectFileType(stream)
	if err != nil {
		return fmt.Errorf("failed to detect file type: %w", err)
	}

	switch fileType {
	case FileTypeGzip:
		decompressed, err := ungzip.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract gzip: %w", err)
		}
		// Recursively check if the decompressed stream contains another format
		return unpackStream(decompressed, output)

	case FileTypeBzip2:
		decompressed, err := unbzip2.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract bzip2: %w", err)
		}
		// Recursively check if the decompressed stream contains another format
		return unpackStream(decompressed, output)

	case FileTypeXZ:
		decompressed, err := unxz.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract xz: %w", err)
		}
		// Recursively check if the decompressed stream contains another format
		return unpackStream(decompressed, output)

	case FileTypeCompress:
		decompressed, err := uncompress.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract .Z: %w", err)
		}
		// Recursively check if the decompressed stream contains another format
		return unpackStream(decompressed, output)

	case FileTypeTar:
		// Tar is the final archive format - extract it
		return untar.ExtractFile(output, reader)

	case FileTypeUnknown:
		return fmt.Errorf("unknown file format")

	default:
		return fmt.Errorf("unsupported file type: %d", fileType)
	}
}
