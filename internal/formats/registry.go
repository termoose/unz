package formats

import (
	"sync"
)

// Registry holds all registered formats
type Registry struct {
	decompressors []Decompressor
	archivers     []Archiver
}

// NewRegistry creates a new format registry
func NewRegistry() *Registry {
	return &Registry{
		decompressors: make([]Decompressor, 0),
		archivers:     make([]Archiver, 0),
	}
}

// RegisterFormat adds a format to the registry. It automatically determines
// whether it's a decompressor or archiver based on the type.
func (r *Registry) RegisterFormat(f Format) {
	switch v := f.(type) {
	case Archiver:
		r.archivers = append(r.archivers, v)
	case Decompressor:
		r.decompressors = append(r.decompressors, v)
	}
}

// DetectDecompressor finds the decompressor that can handle the given magic bytes
func (r *Registry) DetectDecompressor(buffer []byte) Decompressor {
	for _, d := range r.decompressors {
		if d.CanProcess(buffer) {
			return d
		}
	}
	return nil
}

// DetectArchiver finds the archiver that can handle the given magic bytes
func (r *Registry) DetectArchiver(buffer []byte) Archiver {
	for _, a := range r.archivers {
		if a.CanProcess(buffer) {
			return a
		}
	}
	return nil
}

// GetAllExtensions returns all extensions from all formats
func (r *Registry) GetAllExtensions() map[string]Format {
	result := make(map[string]Format)

	for _, d := range r.decompressors {
		for _, ext := range d.Extensions() {
			result[ext] = d
		}
	}

	for _, a := range r.archivers {
		for _, ext := range a.Extensions() {
			result[ext] = a
		}
	}

	return result
}

// Archivers returns all registered archivers
func (r *Registry) Archivers() []Archiver {
	return r.archivers
}

// Decompressors returns all registered decompressors
func (r *Registry) Decompressors() []Decompressor {
	return r.decompressors
}

// GetRequiredBufferSize returns the minimum buffer size needed to detect all formats
func (r *Registry) GetRequiredBufferSize() int {
	maxSize := 512 // Default minimum

	for _, d := range r.decompressors {
		for _, mn := range d.MagicNumbers() {
			required := mn.Offset + len(mn.Bytes)
			maxSize = max(maxSize, required)
		}
	}

	for _, a := range r.archivers {
		for _, mn := range a.MagicNumbers() {
			required := mn.Offset + len(mn.Bytes)
			maxSize = max(maxSize, required)
		}
	}

	return maxSize
}

var (
	// DefaultRegistry is the global format registry
	DefaultRegistry *Registry
	once            sync.Once
)

// GetDefaultRegistry returns the singleton default registry with all formats registered
func GetDefaultRegistry() *Registry {
	once.Do(func() {
		DefaultRegistry = NewRegistry()
	})
	return DefaultRegistry
}

func RegisterFormat(f Format) {
	GetDefaultRegistry().RegisterFormat(f)
}
