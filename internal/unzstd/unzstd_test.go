package unzstd

import (
	"context"
	"os"
	"testing"
)

func TestExtractToFile(t *testing.T) {
	filename := "test_file.zst"
	targetFile := "test_file"

	defer os.Remove(targetFile)

	handle, err := os.Open(filename)
	if err != nil {
		t.Fatalf("could not open file %s: %s", filename, err)
	}
	defer handle.Close()

	err = ExtractToFile(context.Background(), targetFile, handle)
	if err != nil {
		t.Errorf("error extracting file %s: %s", filename, err)
	}

	// Verify the output file exists
	info, err := os.Stat(targetFile)
	if err != nil {
		t.Fatalf("could not stat output file: %s", err)
	}

	if info.Size() == 0 {
		t.Error("output file is empty")
	}

	// Verify content
	content, err := os.ReadFile(targetFile)
	if err != nil {
		t.Fatalf("could not read output file: %s", err)
	}

	expected := "hello\n"
	if string(content) != expected {
		t.Errorf("content = %q, want %q", string(content), expected)
	}
}
