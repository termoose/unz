package untar

import (
	"os"
	"runtime"
	"sync"
)

// writeJob represents a file write operation to be executed by a worker.
type writeJob struct {
	path string
	data []byte
	mode os.FileMode
	size int64
}

// ParallelWriter manages a pool of workers for concurrent file writing.
type ParallelWriter struct {
	jobs      chan writeJob
	wg        sync.WaitGroup
	errOnce   sync.Once
	err       error
	bufPool   *BufferPool
	closeOnce sync.Once
}

// NewParallelWriter creates a new parallel writer with the specified number of workers.
// If numWorkers is 0, it defaults to runtime.NumCPU().
func NewParallelWriter(numWorkers int, bufPool *BufferPool) *ParallelWriter {
	if numWorkers <= 0 {
		numWorkers = runtime.NumCPU()
	}

	pw := &ParallelWriter{
		jobs:    make(chan writeJob, numWorkers*2), // Buffer to reduce blocking
		bufPool: bufPool,
	}

	// Start worker goroutines
	pw.wg.Add(numWorkers)
	for range numWorkers {
		go pw.worker()
	}

	return pw
}

// worker processes write jobs from the channel.
func (pw *ParallelWriter) worker() {
	defer pw.wg.Done()

	for job := range pw.jobs {
		if pw.err != nil {
			// Already have an error, skip remaining jobs
			continue
		}

		if err := pw.writeFile(job); err != nil {
			pw.errOnce.Do(func() {
				pw.err = err
			})
		}
	}
}

// writeFile writes a single file to disk.
func (pw *ParallelWriter) writeFile(job writeJob) error {
	f, err := os.OpenFile(job.path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, job.mode)
	if err != nil {
		return err
	}

	// Preallocate if size is known
	if job.size > 0 {
		f.Truncate(job.size)
	}

	_, err = f.Write(job.data)
	if err != nil {
		f.Close()
		return err
	}

	return f.Close()
}

// Submit adds a file write job to the queue.
// Returns false if the writer has encountered an error.
func (pw *ParallelWriter) Submit(path string, data []byte, mode os.FileMode, size int64) bool {
	if pw.err != nil {
		return false
	}

	// Make a copy of data since the caller may reuse the buffer
	dataCopy := make([]byte, len(data))
	copy(dataCopy, data)

	pw.jobs <- writeJob{
		path: path,
		data: dataCopy,
		mode: mode,
		size: size,
	}

	return true
}

// Close waits for all pending writes to complete and returns any error.
func (pw *ParallelWriter) Close() error {
	pw.closeOnce.Do(func() {
		close(pw.jobs)
	})
	pw.wg.Wait()
	return pw.err
}

// Err returns the first error encountered, if any.
func (pw *ParallelWriter) Err() error {
	return pw.err
}
