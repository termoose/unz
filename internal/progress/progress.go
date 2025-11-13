package progress

import "io"

// Reporter is the interface that unpacker functions use to report progress.
// It is kept minimal and separate from any UI implementation.
type Reporter interface {
	// SetDownloadingAndExtracting sets the operation to downloading and extracting simultaneously
	SetDownloadingAndExtracting()

	// SetExtracting sets the operation to extracting only
	SetExtracting()

	// SetTotal sets the total size in bytes (if known, otherwise 0)
	SetTotal(total int64)

	// SetCurrent updates the current progress in bytes
	SetCurrent(current int64)

	// SetFile sets the current file being processed
	SetFile(filename string)

	// Done signals that the operation is complete
	Done()
}

// Reader wraps an io.Reader and reports progress as data is read.
type Reader struct {
	reader   io.Reader
	reporter Reporter
	current  int64
	lastSent int64
}

// NewReader creates a new progress-reporting reader.
func NewReader(reader io.Reader, reporter Reporter) *Reader {
	return &Reader{
		reader:   reader,
		reporter: reporter,
	}
}

// Read implements io.Reader and reports progress.
func (pr *Reader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)
	pr.current += int64(n)

	// Report progress every 256KB or on completion/error
	if pr.current-pr.lastSent >= 262144 || err != nil {
		pr.reporter.SetCurrent(pr.current)
		pr.lastSent = pr.current
	}

	return n, err
}

// Writer wraps an io.Writer and reports progress as data is written.
type Writer struct {
	writer          io.Writer
	reporter        Reporter
	currentProgress *int64
}

// NewWriter creates a new progress-reporting writer.
func NewWriter(writer io.Writer, reporter Reporter, currentProgress *int64) *Writer {
	return &Writer{
		writer:          writer,
		reporter:        reporter,
		currentProgress: currentProgress,
	}
}

// Write implements io.Writer and reports progress.
func (pw *Writer) Write(p []byte) (n int, err error) {
	n, err = pw.writer.Write(p)
	if n > 0 {
		*pw.currentProgress += int64(n)
		pw.reporter.SetCurrent(*pw.currentProgress)
	}
	return n, err
}
