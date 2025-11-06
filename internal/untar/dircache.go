package untar

// DirectoryCache tracks which directories have been created to avoid
// redundant MkdirAll syscalls during extraction.
type DirectoryCache struct {
	dirs map[string]struct{}
}

// NewDirectoryCache creates a new directory cache.
func NewDirectoryCache() *DirectoryCache {
	return &DirectoryCache{
		dirs: make(map[string]struct{}),
	}
}

// MarkCreated marks a directory path as having been created.
func (dc *DirectoryCache) MarkCreated(path string) {
	dc.dirs[path] = struct{}{}
}

// Exists checks if a directory path has been marked as created.
func (dc *DirectoryCache) Exists(path string) bool {
	_, exists := dc.dirs[path]
	return exists
}
