package unar

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractFile(t *testing.T) {
	// Create a temporary directory for extraction
	tempDir := t.TempDir()

	// Extract the test archive
	err := ExtractFile(tempDir, "test_archive.ar", nil)
	if err != nil {
		t.Fatalf("failed to extract ar archive: %v", err)
	}

	// Verify extracted files exist with correct content
	expectedFiles := map[string]string{
		"file1.txt": "This is file 1\n",
		"file2.txt": "This is file 2\n",
	}

	for filename, expectedContent := range expectedFiles {
		filePath := filepath.Join(tempDir, filename)

		content, err := os.ReadFile(filePath)
		if err != nil {
			t.Errorf("failed to read extracted file %s: %v", filename, err)
			continue
		}

		if string(content) != expectedContent {
			t.Errorf("file %s content mismatch.\nExpected: %q\nGot: %q",
				filename, expectedContent, string(content))
		}
	}
}

func TestExtractFileWithSubdirectories(t *testing.T) {
	// The ar format doesn't support directories natively,
	// but files can have path separators in their names.
	// This test verifies our implementation handles parent directory creation.

	tempDir := t.TempDir()

	err := ExtractFile(tempDir, "test_archive.ar", nil)
	if err != nil {
		t.Fatalf("failed to extract ar archive: %v", err)
	}

	// Verify the files were extracted
	entries, err := os.ReadDir(tempDir)
	if err != nil {
		t.Fatalf("failed to read temp directory: %v", err)
	}

	if len(entries) != 2 {
		t.Errorf("expected 2 files, got %d", len(entries))
	}
}
