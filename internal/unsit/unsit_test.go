package unsit

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractFileM13(t *testing.T) {
	filename := "test_m13.sit"
	targetDir := "test_output_m13"

	defer os.RemoveAll(targetDir)

	err := ExtractFile(targetDir, filename, nil)
	if err != nil {
		t.Fatalf("error extracting StuffIt (method 13): %s", err)
	}

	// Verify target directory was created
	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	// Check that hello_m13.txt was extracted
	extractedFile := filepath.Join(targetDir, "hello_m13.txt")
	fileInfo, err := os.Stat(extractedFile)
	if err != nil {
		t.Fatalf("expected file hello_m13.txt not found: %s", err)
	}

	if fileInfo.IsDir() {
		t.Errorf("hello_m13.txt should not be a directory")
	}

	// Verify file content contains expected text
	content, err := os.ReadFile(extractedFile)
	if err != nil {
		t.Fatalf("could not read extracted file: %s", err)
	}

	if !strings.Contains(string(content), "Repetitive") {
		t.Errorf("extracted file does not contain expected content 'Repetitive'")
	}
}

func TestExtractFileM0(t *testing.T) {
	filename := "test_m0.sit"
	targetDir := "test_output_m0"

	defer os.RemoveAll(targetDir)

	err := ExtractFile(targetDir, filename, nil)
	if err != nil {
		t.Fatalf("error extracting StuffIt (method 0): %s", err)
	}

	// Verify target directory was created
	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	// Check that hello_m0.txt was extracted
	extractedFile := filepath.Join(targetDir, "hello_m0.txt")
	fileInfo, err := os.Stat(extractedFile)
	if err != nil {
		t.Fatalf("expected file hello_m0.txt not found: %s", err)
	}

	if fileInfo.IsDir() {
		t.Errorf("hello_m0.txt should not be a directory")
	}

	// Verify file content
	content, err := os.ReadFile(extractedFile)
	if err != nil {
		t.Fatalf("could not read extracted file: %s", err)
	}

	expectedContent := "Hello World from Method 0 (Store)!"
	if string(content) != expectedContent {
		t.Errorf("extracted file content mismatch: got %q, want %q", string(content), expectedContent)
	}
}

func TestExtractFileComplex(t *testing.T) {
	filename := "test_complex.sit"
	targetDir := "test_output_complex"

	defer os.RemoveAll(targetDir)

	err := ExtractFile(targetDir, filename, nil)
	if err != nil {
		t.Fatalf("error extracting StuffIt (complex): %s", err)
	}

	// Verify target directory was created
	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	// Check for expected files and directories
	expectedFiles := []string{
		"README.txt",
		"config.json",
		"Documents/letter.txt",
		"Documents/report.txt",
		"Documents/Archive/old.txt",
		"Images/photo.jpg",
	}

	for _, expectedFile := range expectedFiles {
		filePath := filepath.Join(targetDir, expectedFile)
		if _, err := os.Stat(filePath); err != nil {
			t.Errorf("expected file %s not found: %s", expectedFile, err)
		}
	}
}

func TestExtractStreamM13(t *testing.T) {
	filename := "test_m13.sit"

	// Skip if test file doesn't exist
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		t.Skip("test_m13.sit not found - skipping test")
	}

	// Read archive into memory
	archiveData, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("could not read test archive: %s", err)
	}

	targetDir := "test_stream_output_m13"
	defer os.RemoveAll(targetDir)

	err = ExtractFromReader(targetDir, bytes.NewReader(archiveData), nil)
	if err != nil {
		t.Fatalf("error extracting StuffIt from stream: %s", err)
	}

	// Verify extraction worked
	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("target should be a directory")
	}

	// Check that hello_m13.txt was extracted
	extractedFile := filepath.Join(targetDir, "hello_m13.txt")
	if _, err := os.Stat(extractedFile); err != nil {
		t.Fatalf("expected file hello_m13.txt not found after stream extraction: %s", err)
	}
}
