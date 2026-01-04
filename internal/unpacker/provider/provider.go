package provider

import (
	"context"
	"io"

	"git.sr.ht/~birkedal/unz/internal/progress"
)

// SourceProvider abstracts different input protocols (file, HTTP, S3, etc.)
type SourceProvider interface {
	// Open opens the source and returns a reader
	Open() (io.Reader, error)

	// Close releases resources
	Close() error

	// CanSeek returns whether this source supports seeking
	CanSeek() bool

	// GetSeeker returns an io.ReadSeeker if CanSeek() is true, otherwise nil
	GetSeeker() io.ReadSeeker

	// GetSize returns the total size if known, or 0 if unknown
	GetSize() int64

	// GetPath returns the original input path/URL for display purposes
	GetPath() string

	// SetupProgress configures the progress reporter for this protocol
	SetupProgress(reporter progress.Reporter)

	// CanTrackProgress returns true if the reader can be wrapped with progress tracking.
	// For file providers, this is false when the format requires seeking (zip, 7z, rar, iso)
	// because wrapping would break seek capability. For streaming providers (HTTP, S3),
	// this is always true since they don't need seeking.
	CanTrackProgress() bool
}

// ProviderFactory creates the appropriate provider based on input URI
type ProviderFactory interface {
	// CanHandle returns true if this factory can handle the given input
	CanHandle(input string) bool

	// Create creates a new provider instance
	Create(ctx context.Context, input string) (SourceProvider, error)
}
