package format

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

// RegisterDecompressor adds a decompressor to the registry
func (r *Registry) RegisterDecompressor(d Decompressor) {
	r.decompressors = append(r.decompressors, d)
}

// RegisterArchiver adds an archiver to the registry
func (r *Registry) RegisterArchiver(a Archiver) {
	r.archivers = append(r.archivers, a)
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
