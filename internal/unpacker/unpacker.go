package unpacker

import (
	"context"
	"fmt"

	"git.sr.ht/~birkedal/unz/internal/progress"
	"git.sr.ht/~birkedal/unz/internal/unpacker/provider"
)

var defaultFactories = []provider.ProviderFactory{
	&provider.S3ProviderFactory{},   // Check S3 first (more specific)
	&provider.HTTPProviderFactory{}, // Then HTTP
	&provider.FileProviderFactory{}, // File is the fallback
}

func Unpack(ctx context.Context, input, output string) error {
	return UnpackWithProgress(ctx, input, output, nil)
}

// UnpackWithProgress unpacks an archive with optional progress reporting.
func UnpackWithProgress(ctx context.Context, input, output string, reporter progress.Reporter) error {
	prov, err := getProvider(ctx, input)
	if err != nil {
		return err
	}
	defer prov.Close()

	// Setup progress reporting
	prov.SetupProgress(reporter)

	// Get reader
	reader, err := prov.Open()
	if err != nil {
		return err
	}

	// Wrap with progress tracking if the provider supports it
	if reporter != nil && prov.CanTrackProgress() {
		reader = progress.NewReader(reader, reporter)
	}

	return unpackStreamWithProgress(ctx, reader, output, prov.GetPath(), prov.CanSeek(), reporter)
}

// getProvider finds and creates the appropriate provider for the given input
func getProvider(ctx context.Context, input string) (provider.SourceProvider, error) {
	for _, factory := range defaultFactories {
		if factory.CanHandle(input) {
			prov, err := factory.Create(ctx, input)
			if err != nil {
				return nil, err
			}
			return prov, nil
		}
	}
	return nil, fmt.Errorf("no provider found for input: %s", input)
}
