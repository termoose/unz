package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
)

// operation represents the type of operation being performed (internal to TUI)
type operation int

const (
	operationDownloadingAndExtracting operation = iota
	operationExtracting
)

// ProgressUpdate is a message sent to update the progress display.
type ProgressUpdate struct {
	Operation operation
	Current   int64
	Total     int64
	Filename  string
	Done      bool
}

// Model is the bubbletea model for displaying progress.
type Model struct {
	progress  progress.Model
	operation operation
	current   int64
	total     int64
	filename  string
	done      bool
}

// NewModel creates a new TUI model for progress display.
func NewModel() Model {
	p := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(50),
		progress.WithoutPercentage(),
	)

	return Model{
		progress: p,
	}
}

// Init initializes the model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Allow Ctrl+C to quit
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}

	case ProgressUpdate:
		m.operation = msg.Operation
		m.current = msg.Current
		m.total = msg.Total
		m.filename = msg.Filename
		m.done = msg.Done

		if m.done {
			return m, tea.Quit
		}

		return m, nil

	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		return m, cmd
	}

	return m, nil
}

// operationToString converts an operation enum to a display string
func operationToString(op operation, current int64) string {
	switch op {
	case operationDownloadingAndExtracting:
		// Cycle through globe emojis based on current progress
		globes := []string{"🌎", "🌍", "🌏"}
		globeIndex := (current / (2 * 1024 * 1024)) % int64(len(globes)) // Change every 2MB
		return fmt.Sprintf("%s 📦 Downloading & Extracting", globes[globeIndex])
	case operationExtracting:
		return "📦 Extracting"
	default:
		return ""
	}
}

// View renders the progress display.
func (m Model) View() string {
	if m.done {
		return "✓ Complete!\n"
	}

	var b strings.Builder

	// Operation header
	opStr := operationToString(m.operation, m.current)
	if opStr != "" {
		b.WriteString(fmt.Sprintf("%s\n", opStr))
	}

	// Current file
	if m.filename != "" {
		// Truncate long filenames
		filename := m.filename
		maxLen := 60
		if len(filename) > maxLen {
			filename = "..." + filename[len(filename)-(maxLen-3):]
		}
		b.WriteString(fmt.Sprintf("   %s\n", filename))
	}

	// Progress bar
	var percent float64
	if m.total > 0 {
		percent = min(float64(m.current)/float64(m.total), 1.0)
	}

	b.WriteString("   " + m.progress.ViewAs(percent) + "\n")

	// Progress text
	if m.total > 0 {
		b.WriteString(fmt.Sprintf("   %s / %s (%.1f%%)\n",
			formatBytes(m.current),
			formatBytes(m.total),
			percent*100,
		))
	} else if m.current > 0 {
		b.WriteString(fmt.Sprintf("   %s processed", formatBytes(m.current)))
	}

	return b.String()
}

// formatBytes converts bytes to human-readable format.
func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB",
		float64(b)/float64(div),
		"KMGTPE"[exp],
	)
}
