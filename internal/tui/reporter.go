package tui

import (
	"git.sr.ht/~birkedal/unz/internal/progress"
	tea "github.com/charmbracelet/bubbletea"
)

// Reporter implements progress.Reporter and sends updates to the bubbletea program.
type Reporter struct {
	program   *tea.Program
	operation operation
	current   int64
	total     int64
	filename  string
}

// NewReporter creates a new TUI progress reporter.
func NewReporter(program *tea.Program) *Reporter {
	return &Reporter{
		program: program,
	}
}

// SetDownloadingAndExtracting sets the operation to downloading and extracting simultaneously.
func (r *Reporter) SetDownloadingAndExtracting() {
	r.operation = operationDownloadingAndExtracting
	r.send()
}

// SetExtracting sets the operation to extracting only.
func (r *Reporter) SetExtracting() {
	r.operation = operationExtracting
	r.send()
}

// SetTotal sets the total size in bytes.
func (r *Reporter) SetTotal(total int64) {
	r.total = total
	r.send()
}

// SetCurrent updates the current progress in bytes.
func (r *Reporter) SetCurrent(current int64) {
	r.current = current
	r.send()
}

// SetFile sets the current file being processed.
func (r *Reporter) SetFile(filename string) {
	r.filename = filename
	r.send()
}

// Done signals that the operation is complete.
func (r *Reporter) Done() {
	r.program.Send(ProgressUpdate{
		Operation: r.operation,
		Current:   r.current,
		Total:     r.total,
		Filename:  r.filename,
		Done:      true,
	})
}

func (r *Reporter) send() {
	r.program.Send(ProgressUpdate{
		Operation: r.operation,
		Current:   r.current,
		Total:     r.total,
		Filename:  r.filename,
		Done:      false,
	})
}

// Ensure Reporter implements progress.Reporter interface.
var _ progress.Reporter = (*Reporter)(nil)
