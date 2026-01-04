package provider

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
)

type fileProvider struct {
	path         string
	file         *os.File
	size         int64
	requiresSeek bool
}

// FileProviderFactory creates file-based providers
type FileProviderFactory struct{}

func (f *FileProviderFactory) CanHandle(input string) bool {
	// File paths don't have a scheme, or have "file://" scheme
	u, err := url.Parse(input)
	if err != nil {
		return true // Assume it's a file path
	}
	return u.Scheme == "" || u.Scheme == "file"
}

func (f *FileProviderFactory) Create(_ context.Context, input string) (SourceProvider, error) {
	file, err := os.Open(input)
	if err != nil {
		return nil, fmt.Errorf("could not open file %s: %w", input, err)
	}

	var size int64
	if stat, err := file.Stat(); err == nil {
		size = stat.Size()
	}

	// Detect if format requires seeking
	requiresSeek, err := detectRequiresSeek(file)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to detect file type: %w", err)
	}

	return &fileProvider{
		path:         input,
		file:         file,
		size:         size,
		requiresSeek: requiresSeek,
	}, nil
}

func (p *fileProvider) Open() (io.Reader, error) {
	return p.file, nil
}

func (p *fileProvider) Close() error {
	if p.file != nil {
		return p.file.Close()
	}
	return nil
}

func (p *fileProvider) CanSeek() bool {
	return true
}

func (p *fileProvider) GetSeeker() io.ReadSeeker {
	return p.file
}

func (p *fileProvider) GetSize() int64 {
	return p.size
}

func (p *fileProvider) GetPath() string {
	return p.path
}

func (p *fileProvider) SetupProgress(reporter progress.Reporter) {
	if reporter != nil {
		reporter.SetExtracting()
		reporter.SetFile(p.path)
		if p.size > 0 {
			reporter.SetTotal(p.size)
		}
	}
}

// CanTrackProgress returns false if the format requires seeking (zip, 7z, rar, iso)
func (p *fileProvider) CanTrackProgress() bool {
	return !p.requiresSeek
}

// detectRequiresSeek checks if the file at the stream requires seeking for extraction.
// It uses the format registry to determine this automatically.
// Returns true if the format requires seeking (e.g., zip, 7z, rar, iso).
// The stream is automatically seeked back to the beginning before returning.
func detectRequiresSeek(stream io.ReadSeeker) (bool, error) {
	// Get the default registry
	registry := formats.GetDefaultRegistry()

	// Read enough bytes to detect all registered formats
	bufferSize := registry.GetRequiredBufferSize()
	buffer := make([]byte, bufferSize)
	n, err := io.ReadFull(stream, buffer)
	if err != nil && err != io.ErrUnexpectedEOF {
		return false, err
	}

	// Seek back to start before returning
	_, err = stream.Seek(0, io.SeekStart)
	if err != nil {
		return false, err
	}

	// Check if it's an archiver format (archivers can require seeking)
	if archiver := registry.DetectArchiver(buffer[:n]); archiver != nil {
		return archiver.RequiresSeek(), nil
	}

	// Decompressors don't require seeking, and if it's not detected
	// as an archiver, we assume it doesn't require seeking
	return false, nil
}
