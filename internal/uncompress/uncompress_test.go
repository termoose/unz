package uncompress

import (
	"context"
	"os"
	"testing"
)

func TestExtractToFile(t *testing.T) {
	inputFile := "test_file.txt.Z"
	outputFile := "test_output.txt"
	expectedContent := "This is a test file for .Z compression format. It contains some text to compress.\n"

	// Clean up output file if it exists
	defer os.Remove(outputFile)

	// Open the compressed file
	fileHandle, err := os.Open(inputFile)
	if err != nil {
		t.Fatalf("could not open test file %s: %v", inputFile, err)
	}
	defer fileHandle.Close()

	// Extract the file
	err = ExtractToFile(context.Background(), outputFile, fileHandle)
	if err != nil {
		t.Fatalf("failed to extract file: %v", err)
	}

	// Verify the output file exists
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Fatalf("output file %s was not created", outputFile)
	}

	// Read and verify the content
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("could not read output file: %v", err)
	}

	if string(content) != expectedContent {
		t.Errorf("content mismatch.\nExpected: %q\nGot: %q", expectedContent, string(content))
	}
}
