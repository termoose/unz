package format

import (
	"sync"
)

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

// Init initializes all format registrations
// This should be called by the main package after importing all format packages
func Init() {
	GetDefaultRegistry()
}
