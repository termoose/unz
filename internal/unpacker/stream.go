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

// unpackStream recursively detects and unpacks a stream based on magic numbers.
// canSeek indicates if the stream supports seeking (e.g., file vs HTTP stream).
// parallel enables parallel decompression and extraction where supported.
func unpackStream(stream io.Reader, output string, inputPath string, canSeek bool, parallel bool) error {
	fileType, reader, err := detectFileType(stream)
	if err != nil {
		return fmt.Errorf("failed to detect file type: %w", err)
	}

	switch fileType {
	case FileTypeGzip:
		var decompressed io.Reader
		var err error

		if parallel {
			decompressed, err = ungzip.ExtractParallel(reader)
		} else {
			decompressed, err = ungzip.Extract(reader)
		}

		if err != nil {
			return fmt.Errorf("failed to extract gzip: %w", err)
		}

		return unpackStream(decompressed, output, inputPath, canSeek, parallel)

	case FileTypeBzip2:
		var decompressed io.Reader
		var err error

		if parallel {
			decompressed, err = unbzip2.ExtractParallel(reader)
		} else {
			decompressed, err = unbzip2.Extract(reader)
		}

		if err != nil {
			return fmt.Errorf("failed to extract bzip2: %w", err)
		}

		return unpackStream(decompressed, output, inputPath, canSeek, parallel)

	case FileTypeXZ:
		decompressed, err := unxz.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract xz: %w", err)
		}

		return unpackStream(decompressed, output, inputPath, canSeek, parallel)

	case FileTypeCompress:
		decompressed, err := uncompress.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract .Z: %w", err)
		}

		return unpackStream(decompressed, output, inputPath, canSeek, parallel)

	case FileTypeTar:
		if parallel {
			return untar.ExtractFileParallel(output, reader)
		}
		return untar.ExtractFile(output, reader)

	case FileTypeZip:
		// ZIP requires seeking, so handle differently based on stream capabilities
		if !canSeek {
			// For non-seekable streams, write to a temp file first
			return unzip.ExtractStream(output, reader)
		}
		// For seekable streams (files), use parallel extraction if enabled
		if parallel {
			return unzip.ExtractFileParallel(output, inputPath)
		}
		return unzip.ExtractFile(output, inputPath)

	case FileTypeUnknown:
		return fmt.Errorf("unknown file format")

	default:
		return fmt.Errorf("unsupported file type: %d", fileType)
	}
}
