package unpacker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"

	// Import all format packages to trigger their init() self-registration
	_ "git.sr.ht/~birkedal/unz/internal/un7zip"
	_ "git.sr.ht/~birkedal/unz/internal/unbzip2"
	_ "git.sr.ht/~birkedal/unz/internal/uncompress"
	_ "git.sr.ht/~birkedal/unz/internal/ungzip"
	_ "git.sr.ht/~birkedal/unz/internal/uniso"
	_ "git.sr.ht/~birkedal/unz/internal/unlz4"
	_ "git.sr.ht/~birkedal/unz/internal/unrar"
	_ "git.sr.ht/~birkedal/unz/internal/untar"
	_ "git.sr.ht/~birkedal/unz/internal/unxz"
	_ "git.sr.ht/~birkedal/unz/internal/unzip"
	_ "git.sr.ht/~birkedal/unz/internal/unzstd"
)

// unpackStreamWithProgress is like unpackStream but with optional progress reporting.
func unpackStreamWithProgress(ctx context.Context, stream io.Reader, output string, inputPath string, canSeek bool, reporter progress.Reporter) error {
	magicBytes, err := readMagicBytes(stream)
	if err != nil {
		return err
	}

	// Create a new reader that includes the buffered data
	reader := io.MultiReader(bytes.NewReader(magicBytes), stream)

	// Get the default registry
	registry := formats.GetDefaultRegistry()

	// Try to detect a decompressor first (compression formats come before archive formats)
	if decompressor := registry.DetectDecompressor(magicBytes); decompressor != nil {
		decompressed, err := decompressor.Decompress(ctx, reader)
		if err != nil {
			return fmt.Errorf("failed to decompress %s: %w", decompressor.Name(), err)
		}

		// Recursively process the decompressed stream
		return unpackStreamWithProgress(ctx, decompressed, output, inputPath, canSeek, reporter)
	}

	// Try to detect an archiver
	if archiver := registry.DetectArchiver(magicBytes); archiver != nil {
		// Update progress to "Extracting" for local files
		if reporter != nil && canSeek {
			reporter.SetExtracting()
		}

		// Determine if we should create a subdirectory for the extracted files
		actualOutput := output
		if canSeek {
			// For seekable files, check if we should create a subdirectory
			shouldCreateSubdir, err := archiver.ShouldCreateSubdirFile(inputPath)
			if err == nil && shouldCreateSubdir {
				// Create subdirectory named after the archive (without extension)
				baseName := filepath.Base(inputPath)
				// Remove all known extensions
				for ext := range registry.GetAllExtensions() {
					baseName = strings.TrimSuffix(baseName, ext)
				}
				actualOutput = filepath.Join(output, baseName)
			}
		}
		// Note: We don't check ShouldCreateSubdirStream for non-seekable streams
		// because calling it would consume the stream. For non-seekable streams,
		// we extract directly to the output directory.

		// Handle archives that require seeking
		if archiver.RequiresSeek() {
			if !canSeek {
				// For non-seekable streams, use ExtractStream which writes to temp file
				return archiver.ExtractStream(actualOutput, reader, reporter)
			}
			// For seekable streams, use ExtractFile with the original path
			return archiver.ExtractFile(actualOutput, inputPath, reporter)
		}

		// For archives that don't require seeking (tar), extract from stream
		return archiver.ExtractStream(actualOutput, reader, reporter)
	}

	// If we reach here with an unknown format, it might be a plain compressed file
	// (e.g., .gz, .bz2, .xz without a tar archive inside)
	// Write the decompressed data to a file
	return extractPlainFile(output, reader, inputPath)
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

	// Get all extensions from the registry
	registry := formats.GetDefaultRegistry()
	allExtensions := registry.GetAllExtensions()

	// Try to remove known extensions
	for ext := range allExtensions {
		if strings.HasSuffix(name, ext) {
			return strings.TrimSuffix(name, ext)
		}
	}

	// If no known extension, just append ".decompressed"
	return name + ".decompressed"
}

func readMagicBytes(stream io.Reader) ([]byte, error) {
	// Get the default registry
	registry := formats.GetDefaultRegistry()

	// Read up to the required buffer size to detect all registered formats
	// We use io.ReadAtLeast to ensure we get at least 512 bytes (enough for most formats)
	// but we'll try to read the full buffer size if available
	bufferSize := registry.GetRequiredBufferSize()
	buffer := make([]byte, bufferSize)

	// Try to read at least 512 bytes, but accept less if that's all that's available
	minRead := min(bufferSize, 512)
	n, err := io.ReadAtLeast(stream, buffer, minRead)

	// Accept partial reads - we'll work with whatever we get
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return nil, fmt.Errorf("failed to read magic bytes: %w", err)
	}

	return buffer[:n], nil
}
