package unbzip2

import (
	"context"
	"os"
	"testing"
)

func TestExtractToFile(t *testing.T) {
	filename := "test_file.bz2"
	targetFile := "test_file"

	defer os.Remove(targetFile)

	handle, err := os.Open(filename)
	if err != nil {
		t.Fatalf("could not open file %s: %s", filename, err)
	}

	err = ExtractToFile(context.Background(), targetFile, handle)
	if err != nil {
		t.Errorf("error extracting file %s: %s", filename, err)
	}

	fileInfo, err := os.Stat(targetFile)
	if err != nil {
		t.Errorf("could not stat file %s: %s", targetFile, err)
	}

	if fileInfo.IsDir() {
		t.Errorf("%s should not be a directory", targetFile)
	}

	if fileInfo.Size() != int64(len("hello\n")) {
		t.Errorf("size mismatch of extracted file")
	}
}
