package unpacker

import (
	"fmt"
	"io"

	"git.sr.ht/~birkedal/unz/internal/unbzip2"
	"git.sr.ht/~birkedal/unz/internal/uncompress"
	"git.sr.ht/~birkedal/unz/internal/ungzip"
	"git.sr.ht/~birkedal/unz/internal/untar"
	"git.sr.ht/~birkedal/unz/internal/unxz"
	"git.sr.ht/~birkedal/unz/internal/unzip"
)

// unpackStream recursively detects and unpacks a stream based on magic numbers
func unpackStream(stream io.Reader, output string, inputPath string) error {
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

		return unpackStream(decompressed, output, inputPath)

	case FileTypeBzip2:
		decompressed, err := unbzip2.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract bzip2: %w", err)
		}

		return unpackStream(decompressed, output, inputPath)

	case FileTypeXZ:
		decompressed, err := unxz.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract xz: %w", err)
		}

		return unpackStream(decompressed, output, inputPath)

	case FileTypeCompress:
		decompressed, err := uncompress.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract .Z: %w", err)
		}

		return unpackStream(decompressed, output, inputPath)

	case FileTypeTar:
		// Tar is the final archive format, we just extract it
		return untar.ExtractFile(output, reader)

	case FileTypeZip:
		// Zip is a final archive format
		return unzip.ExtractFile(output, inputPath)

	case FileTypeUnknown:
		return fmt.Errorf("unknown file format")

	default:
		return fmt.Errorf("unsupported file type: %d", fileType)
	}
}
