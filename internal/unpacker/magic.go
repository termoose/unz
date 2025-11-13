package unpacker

import (
	"io"

	"git.sr.ht/~birkedal/unz/internal/formats"
)

// detectRequiresSeek checks if the file at the stream requires seeking for extraction.
// It uses the format registry to determine this automatically.
// Returns true if the format requires seeking (e.g., zip, 7z, rar, iso).
// The stream is automatically seeked back to the beginning before returning.
func detectRequiresSeek(stream io.ReadSeeker) (bool, error) {
	// Read enough bytes to detect most formats
	// This covers most magic bytes which are at the start of the file
	buffer := make([]byte, 512)
	n, err := io.ReadFull(stream, buffer)
	if err != nil && err != io.ErrUnexpectedEOF {
		return false, err
	}

	// Seek back to start before returning
	_, err = stream.Seek(0, io.SeekStart)
	if err != nil {
		return false, err
	}

	// Get the default registry
	registry := formats.GetDefaultRegistry()

	// Check if it's an archiver format (archivers can require seeking)
	if archiver := registry.DetectArchiver(buffer[:n]); archiver != nil {
		return archiver.RequiresSeek(), nil
	}

	// Decompressors don't require seeking, and if it's not detected
	// as an archiver, we assume it doesn't require seeking
	return false, nil
}
