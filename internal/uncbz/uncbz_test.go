package uncbz

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtractCBZ(t *testing.T) {
	filename := "test_archive.cbz"
	targetDir := "test_cbz"

	defer os.RemoveAll(targetDir)

	err := ExtractFile(targetDir, filename, nil)
	if err != nil {
		t.Fatalf("error extracting cbz: %s", err)
	}

	// Check that all 3 pages were extracted
	expectedFiles := []string{"page1.png", "page2.png", "page3.png"}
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
