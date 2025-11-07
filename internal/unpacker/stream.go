package unpacker

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"git.sr.ht/~birkedal/unz/internal/progress"
	"git.sr.ht/~birkedal/unz/internal/un7zip"
	"git.sr.ht/~birkedal/unz/internal/unbzip2"
	"git.sr.ht/~birkedal/unz/internal/uncompress"
	"git.sr.ht/~birkedal/unz/internal/ungzip"
	"git.sr.ht/~birkedal/unz/internal/untar"
	"git.sr.ht/~birkedal/unz/internal/unxz"
	"git.sr.ht/~birkedal/unz/internal/unzip"
)

// unpackStream recursively detects and unpacks a stream based on magic numbers.
// canSeek indicates if the stream supports seeking (e.g., file vs HTTP stream).
func unpackStream(stream io.Reader, output string, inputPath string, canSeek bool) error {
	return unpackStreamWithProgress(stream, output, inputPath, canSeek, nil)
}

// unpackStreamWithProgress is like unpackStream but with optional progress reporting.
func unpackStreamWithProgress(stream io.Reader, output string, inputPath string, canSeek bool, reporter progress.Reporter) error {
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

		return unpackStreamWithProgress(decompressed, output, inputPath, canSeek, reporter)

	case FileTypeBzip2:
		decompressed, err := unbzip2.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract bzip2: %w", err)
		}

		return unpackStreamWithProgress(decompressed, output, inputPath, canSeek, reporter)

	case FileTypeXZ:
		decompressed, err := unxz.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract xz: %w", err)
		}

		return unpackStreamWithProgress(decompressed, output, inputPath, canSeek, reporter)

	case FileTypeCompress:
		decompressed, err := uncompress.Extract(reader)
		if err != nil {
			return fmt.Errorf("failed to extract .Z: %w", err)
		}

		return unpackStreamWithProgress(decompressed, output, inputPath, canSeek, reporter)

	case FileTypeTar:
		// Tar is the final archive format, we just extract it
		// Only update operation to "Extracting" for local files (canSeek=true)
		// For HTTP streams (canSeek=false), keep "Downloading & Extracting"
		if reporter != nil && canSeek {
			reporter.SetExtracting()
		}
		return untar.ExtractStreamWithProgress(output, reader, reporter)

	case FileTypeZip:
		// ZIP requires seeking, so handle differently based on stream capabilities
		if !canSeek {
			// For non-seekable streams, write to a temp file first
			return unzip.ExtractStream(output, reader)
		}
		return unzip.ExtractFile(output, inputPath)

	case FileType7z:
		// 7z requires seeking, so handle differently based on stream capabilities
		if !canSeek {
			// For non-seekable streams, write to a temp file first
			return un7zip.ExtractStream(output, reader, reporter)
		}
		return un7zip.ExtractFile(output, inputPath, reporter)

	case FileTypeUnknown:
		// If we reach here with an unknown format, it might be a plain compressed file
		// (e.g., .gz, .bz2, .xz without a tar archive inside)
		// Write the decompressed data to a file
		return extractPlainFile(output, reader, inputPath)

	default:
		return fmt.Errorf("unsupported file type: %d", fileType)
	}
}

// extractPlainFile writes decompressed data to a file
// This handles standalone compressed files like .gz, .bz2, .xz without tar
func extractPlainFile(targetDirectory string, reader io.Reader, inputPath string) error {
	// Determine output filename by removing compression extension
	outputFilename := determineOutputFilename(inputPath)

	outputPath := filepath.Join(targetDirectory, outputFilename)

	// Create output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("could not create output file %s: %w", outputPath, err)
	}
	defer outFile.Close()

	// Copy decompressed data to file
	_, err = io.Copy(outFile, reader)
	if err != nil {
		return fmt.Errorf("could not write decompressed data: %w", err)
	}

	return nil
}

// determineOutputFilename removes compression/archive extensions to get the output filename
func determineOutputFilename(inputPath string) string {
	// Extract base filename from path (handles both file paths and URLs)
	name := filepath.Base(inputPath)

	// Try to remove known extensions by checking all registered formats
	for _, extensions := range fileTypeExtensions {
		for _, ext := range extensions {
			if strings.HasSuffix(name, ext) {
				return strings.TrimSuffix(name, ext)
			}
		}
	}

	// If no known extension, just append ".decompressed"
	return name + ".decompressed"
}
