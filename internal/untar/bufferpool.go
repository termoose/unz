package untar

import "sync"

// BufferPool manages a pool of reusable buffers to reduce allocations
// and GC pressure during file extraction.
type BufferPool struct {
	pool *sync.Pool
}

// NewBufferPool creates a new buffer pool with the specified buffer size.
func NewBufferPool(bufferSize int) *BufferPool {
	return &BufferPool{
		pool: &sync.Pool{
			New: func() interface{} {
				buf := make([]byte, bufferSize)
				return &buf
			},
		},
	}
}

// Get retrieves a buffer from the pool.
func (bp *BufferPool) Get() []byte {
	bufPtr := bp.pool.Get().(*[]byte)
	return *bufPtr
}

// Put returns a buffer to the pool for reuse.
func (bp *BufferPool) Put(buf []byte) {
	bp.pool.Put(&buf)
}
