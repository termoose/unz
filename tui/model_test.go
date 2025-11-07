package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/progress"
)

func TestOperationToString(t *testing.T) {
	tests := []struct {
		name     string
		op       operation
		current  int64
		expected string
	}{
		{
			name:     "DownloadingAndExtracting - globe 1",
			op:       operationDownloadingAndExtracting,
			current:  0,
			expected: "🌎 📦 Downloading & Extracting",
		},
		{
			name:     "DownloadingAndExtracting - globe 2",
			op:       operationDownloadingAndExtracting,
			current:  2 * 1024 * 1024, // 2MB
			expected: "🌍 📦 Downloading & Extracting",
		},
		{
			name:     "DownloadingAndExtracting - globe 3",
			op:       operationDownloadingAndExtracting,
			current:  4 * 1024 * 1024, // 4MB
			expected: "🌏 📦 Downloading & Extracting",
		},
		{
			name:     "Extracting",
			op:       operationExtracting,
			current:  0,
			expected: "📦 Extracting",
		},
		{
			name:     "Unknown operation",
			op:       operation(999),
			current:  0,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := operationToString(tt.op, tt.current)
			if result != tt.expected {
				t.Errorf("operationToString(%v, %d) = %q, want %q", tt.op, tt.current, result, tt.expected)
			}
		})
	}
}

func TestModelView_Extracting(t *testing.T) {
	model := Model{
		progress:  progress.New(progress.WithDefaultGradient(), progress.WithWidth(50)),
		operation: operationExtracting,
		current:   1024 * 1024 * 50,  // 50 MB
		total:     1024 * 1024 * 100, // 100 MB
		filename:  "test/file.txt",
		done:      false,
	}

	view := model.View()

	// Check that the operation is displayed
	if !strings.Contains(view, "📦 Extracting") {
		t.Error("View should contain '📦 Extracting'")
	}

	// Check that the filename is displayed
	if !strings.Contains(view, "test/file.txt") {
		t.Error("View should contain filename 'test/file.txt'")
	}

	// Check that progress percentage is shown
	if !strings.Contains(view, "50.0 MB / 100.0 MB") {
		t.Error("View should contain '50.0 MB / 100.0 MB'")
	}

	if !strings.Contains(view, "50.0%") {
		t.Error("View should contain '50.0%'")
	}
}

func TestModelView_DownloadingAndExtracting(t *testing.T) {
	model := Model{
		progress:  progress.New(progress.WithDefaultGradient(), progress.WithWidth(50)),
		operation: operationDownloadingAndExtracting,
		current:   1024 * 1024 * 15,  // 15 MB
		total:     1024 * 1024 * 300, // 300 MB
		filename:  "https://example.com/archive.tar.gz",
		done:      false,
	}

	view := model.View()

	// Check that the operation is displayed with a globe emoji
	if !strings.Contains(view, "Downloading & Extracting") {
		t.Error("View should contain 'Downloading & Extracting'")
	}

	// Check for one of the globe emojis
	hasGlobe := strings.Contains(view, "🌎") || strings.Contains(view, "🌍") || strings.Contains(view, "🌏")
	if !hasGlobe {
		t.Error("View should contain a globe emoji (🌎, 🌍, or 🌏)")
	}

	// Check that the URL is displayed (truncated)
	if !strings.Contains(view, "example.com") {
		t.Error("View should contain part of the URL")
	}

	// Check that progress is shown
	if !strings.Contains(view, "15.0 MB / 300.0 MB") {
		t.Error("View should contain '15.0 MB / 300.0 MB'")
	}

	if !strings.Contains(view, "5.0%") {
		t.Error("View should contain '5.0%'")
	}
}

func TestModelView_UnknownTotal(t *testing.T) {
	model := Model{
		progress:  progress.New(progress.WithDefaultGradient(), progress.WithWidth(50)),
		operation: operationExtracting,
		current:   1024 * 1024 * 50, // 50 MB
		total:     0,                // Unknown total
		filename:  "test/file.txt",
		done:      false,
	}

	view := model.View()

	// Check that bytes processed is shown
	if !strings.Contains(view, "50.0 MB processed") {
		t.Error("View should contain '50.0 MB processed' when total is unknown")
	}
}

func TestModelView_NoProgress(t *testing.T) {
	model := Model{
		progress:  progress.New(progress.WithDefaultGradient(), progress.WithWidth(50)),
		operation: operationExtracting,
		current:   0,
		total:     0,
		filename:  "test/file.txt",
		done:      false,
	}

	view := model.View()

	// Check that operation header is shown
	if !strings.Contains(view, "📦 Extracting") {
		t.Error("View should contain '📦 Extracting'")
	}

	// Check that filename is shown
	if !strings.Contains(view, "test/file.txt") {
		t.Error("View should contain filename even with no progress")
	}
}

func TestModelView_Done(t *testing.T) {
	model := Model{
		progress: progress.New(progress.WithDefaultGradient(), progress.WithWidth(50)),
		done:     true,
	}

	view := model.View()

	// Check that completion message is shown
	if !strings.Contains(view, "✓ Complete!") {
		t.Error("View should contain '✓ Complete!' when done")
	}

	// Should not show other elements
	if strings.Contains(view, "Extracting") {
		t.Error("View should not show operation when done")
	}
}

func TestModelView_LongFilename(t *testing.T) {
	longFilename := "very/long/path/to/some/deeply/nested/directory/structure/with/a/very/long/filename.txt"

	model := Model{
		progress:  progress.New(progress.WithDefaultGradient(), progress.WithWidth(50)),
		operation: operationExtracting,
		current:   1024,
		total:     2048,
		filename:  longFilename,
		done:      false,
	}

	view := model.View()

	// Long filenames should be truncated with "..."
	if strings.Contains(view, longFilename) {
		t.Error("View should truncate long filenames")
	}

	if !strings.Contains(view, "...") {
		t.Error("View should contain '...' for truncated filenames")
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		name     string
		bytes    int64
		expected string
	}{
		{
			name:     "Bytes",
			bytes:    512,
			expected: "512 B",
		},
		{
			name:     "Kilobytes",
			bytes:    1024 * 5,
			expected: "5.0 KB",
		},
		{
			name:     "Megabytes",
			bytes:    1024 * 1024 * 10,
			expected: "10.0 MB",
		},
		{
			name:     "Gigabytes",
			bytes:    1024 * 1024 * 1024 * 2,
			expected: "2.0 GB",
		},
		{
			name:     "Zero bytes",
			bytes:    0,
			expected: "0 B",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatBytes(tt.bytes)
			if result != tt.expected {
				t.Errorf("formatBytes(%d) = %q, want %q", tt.bytes, result, tt.expected)
			}
		})
	}
}
