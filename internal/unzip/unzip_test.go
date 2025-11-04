package unzip

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExtract(t *testing.T) {
	filename := "test_archive.zip"
	targetDir := "test"

	defer os.RemoveAll(targetDir)

	err := ExtractFile(targetDir, filename)
	if err != nil {
		t.Errorf("error extracting zip: %s", err)
	}

	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	fileInfo, err := os.Stat(filepath.Join(targetDir, "test_archive/folder/2"))
	if err != nil {
		t.Fatalf("no stats for file: %s", err)
	}

	if fileInfo.IsDir() {
		t.Errorf("it should not be a directory")
	}
}

func TestExtractParallel(t *testing.T) {
	filename := "test_archive.zip"
	targetDir := "test_parallel"

	defer os.RemoveAll(targetDir)

	err := ExtractFileParallel(targetDir, filename)
	if err != nil {
		t.Errorf("error extracting zip in parallel: %s", err)
	}

	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	fileInfo, err := os.Stat(filepath.Join(targetDir, "test_archive/folder/2"))
	if err != nil {
		t.Fatalf("no stats for file: %s", err)
	}

	if fileInfo.IsDir() {
		t.Errorf("it should not be a directory")
	}
}

func TestExtractParallelVsSerial(t *testing.T) {
	filename := "test_archive.zip"
	serialDir := "test_serial"
	parallelDir := "test_parallel_compare"

	defer os.RemoveAll(serialDir)
	defer os.RemoveAll(parallelDir)

	// Extract with serial mode
	err := ExtractFile(serialDir, filename)
	if err != nil {
		t.Fatalf("error extracting zip serially: %s", err)
	}

	// Extract with parallel mode
	err = ExtractFileParallel(parallelDir, filename)
	if err != nil {
		t.Fatalf("error extracting zip in parallel: %s", err)
	}

	// Verify both extracted the same files
	expectedFile := "test_archive/folder/2"

	serialFile := filepath.Join(serialDir, expectedFile)
	parallelFile := filepath.Join(parallelDir, expectedFile)

	serialInfo, err := os.Stat(serialFile)
	if err != nil {
		t.Fatalf("serial extraction missing file: %s", err)
	}

	parallelInfo, err := os.Stat(parallelFile)
	if err != nil {
		t.Fatalf("parallel extraction missing file: %s", err)
	}

	if serialInfo.Size() != parallelInfo.Size() {
		t.Errorf("file sizes differ: serial=%d, parallel=%d", serialInfo.Size(), parallelInfo.Size())
	}
}
