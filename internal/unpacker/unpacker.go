package unpacker

import (
	"fmt"

	"git.sr.ht/~birkedal/unz/internal/progress"
	"git.sr.ht/~birkedal/unz/internal/unpacker/provider"
)

var defaultFactories = []provider.ProviderFactory{
	&provider.S3ProviderFactory{},   // Check S3 first (more specific)
	&provider.HTTPProviderFactory{}, // Then HTTP
	&provider.FileProviderFactory{}, // File is the fallback
}

func Unpack(input, output string) error {
	return UnpackWithProgress(input, output, nil)
}

// UnpackWithProgress unpacks an archive with optional progress reporting.
func UnpackWithProgress(input, output string, reporter progress.Reporter) error {
	prov, err := getProvider(input)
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

	return unpackStreamWithProgress(reader, output, prov.GetPath(), prov.CanSeek(), reporter)
}

// getProvider finds and creates the appropriate provider for the given input
func getProvider(input string) (provider.SourceProvider, error) {
	for _, factory := range defaultFactories {
		if factory.CanHandle(input) {
			prov, err := factory.Create(input)
			if err != nil {
				return nil, err
			}
			return prov, nil
		}
	}
	return nil, fmt.Errorf("no provider found for input: %s", input)
}
