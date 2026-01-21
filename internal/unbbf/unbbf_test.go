package unbbf

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtract(t *testing.T) {
	filename := "test_archive.bbf"
	targetDir := "test"

	defer os.RemoveAll(targetDir)

	handle, err := os.Open(filename)
	if err != nil {
		t.Fatalf("could not open file: %s", filename)
	}
	defer handle.Close()

	err = ExtractFile(targetDir, filename, nil)
	if err != nil {
		t.Fatalf("error extracting bbf: %s", err)
	}

	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	// Check that all 3 pages were extracted (p1.png, p2.png, p3.png)
	expectedFiles := []string{"p1.png", "p2.png", "p3.png"}
	for _, expected := range expectedFiles {
		fileInfo, err := os.Stat(filepath.Join(targetDir, expected))
		if err != nil {
			t.Errorf("expected file %s not found: %s", expected, err)
			continue
		}

		if fileInfo.IsDir() {
			t.Errorf("expected %s to be a file, not a directory", expected)
		}

		if fileInfo.Size() == 0 {
			t.Errorf("expected %s to have content, but it's empty", expected)
		}
	}
}

func TestExtractFromReader(t *testing.T) {
	filename := "test_archive.bbf"
	targetDir := "test_stream"

	defer os.RemoveAll(targetDir)

	handle, err := os.Open(filename)
	if err != nil {
		t.Fatalf("could not open file: %s", filename)
	}
	defer handle.Close()

	err = ExtractFromReader(targetDir, handle, nil)
	if err != nil {
		t.Fatalf("error extracting bbf from reader: %s", err)
	}

	// Check that all 3 pages were extracted
	expectedFiles := []string{"p1.png", "p2.png", "p3.png"}
	for _, expected := range expectedFiles {
		fileInfo, err := os.Stat(filepath.Join(targetDir, expected))
		if err != nil {
			t.Errorf("expected file %s not found: %s", expected, err)
			continue
		}

		if fileInfo.IsDir() {
			t.Errorf("expected %s to be a file, not a directory", expected)
		}
	}
}
