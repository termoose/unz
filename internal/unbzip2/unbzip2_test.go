package unbzip2

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestExtractFile(t *testing.T) {
	filename := "test_file.bz2"
	targetFile := "test_file"

	defer os.Remove(targetFile)

	handle, err := os.Open(filename)
	if err != nil {
		t.Fatalf("could not open file %s: %s", filename, err)
	}

	err = ExtractFile(targetFile, handle)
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

func TestExtractSerial(t *testing.T) {
	filename := "test_file.bz2"

	handle, err := os.Open(filename)
	if err != nil {
		t.Fatalf("could not open file %s: %s", filename, err)
	}
	defer handle.Close()

	reader, err := Extract(handle)
	if err != nil {
		t.Fatalf("error creating serial bzip2 reader: %s", err)
	}

	var buf bytes.Buffer
	_, err = io.Copy(&buf, reader)
	if err != nil {
		t.Fatalf("error reading from serial bzip2 reader: %s", err)
	}

	if buf.String() != "hello\n" {
		t.Errorf("content mismatch: got %q, want %q", buf.String(), "hello\n")
	}
}

func TestExtractParallel(t *testing.T) {
	filename := "test_file.bz2"

	handle, err := os.Open(filename)
	if err != nil {
		t.Fatalf("could not open file %s: %s", filename, err)
	}
	defer handle.Close()

	reader, err := ExtractParallel(handle)
	if err != nil {
		t.Fatalf("error creating parallel bzip2 reader: %s", err)
	}

	var buf bytes.Buffer
	_, err = io.Copy(&buf, reader)
	if err != nil {
		t.Fatalf("error reading from parallel bzip2 reader: %s", err)
	}

	if buf.String() != "hello\n" {
		t.Errorf("content mismatch: got %q, want %q", buf.String(), "hello\n")
	}
}

func TestExtractParallelVsSerial(t *testing.T) {
	filename := "test_file.bz2"

	// Test serial extraction
	serialHandle, err := os.Open(filename)
	if err != nil {
		t.Fatalf("could not open file %s: %s", filename, err)
	}
	defer serialHandle.Close()

	serialReader, err := Extract(serialHandle)
	if err != nil {
		t.Fatalf("error creating serial reader: %s", err)
	}

	var serialBuf bytes.Buffer
	_, err = io.Copy(&serialBuf, serialReader)
	if err != nil {
		t.Fatalf("error reading serial: %s", err)
	}

	// Test parallel extraction
	parallelHandle, err := os.Open(filename)
	if err != nil {
		t.Fatalf("could not open file %s: %s", filename, err)
	}
	defer parallelHandle.Close()

	parallelReader, err := ExtractParallel(parallelHandle)
	if err != nil {
		t.Fatalf("error creating parallel reader: %s", err)
	}

	var parallelBuf bytes.Buffer
	_, err = io.Copy(&parallelBuf, parallelReader)
	if err != nil {
		t.Fatalf("error reading parallel: %s", err)
	}

	// Compare results
	if serialBuf.String() != parallelBuf.String() {
		t.Errorf("serial and parallel results differ:\nserial: %q\nparallel: %q",
			serialBuf.String(), parallelBuf.String())
	}

	if serialBuf.String() != "hello\n" {
		t.Errorf("unexpected content: got %q, want %q", serialBuf.String(), "hello\n")
	}
}
