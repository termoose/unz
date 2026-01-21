package uncbr

import (
	"os"
	"testing"
)

func TestExtractFile(t *testing.T) {
	filename := "test_archive.cbr"
	targetDir := "test_output"

	defer os.RemoveAll(targetDir)

	err := ExtractFile(targetDir, filename, nil)
	if err != nil {
		t.Fatalf("error extracting CBR: %s", err)
	}

	// Verify target directory was created
	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	// Check that at least some files were extracted
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		t.Fatalf("could not read target directory: %s", err)
	}

	if len(entries) == 0 {
		t.Error("no files were extracted")
	}
}
