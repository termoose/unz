package unpacker

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"git.sr.ht/~birkedal/unz/internal/formats"
)

func TestDetectGzipMagicNumber(t *testing.T) {
	// Gzip magic number: 1F 8B
	data := []byte{0x1F, 0x8B, 0x08, 0x00, 0x00}

	registry := formats.GetDefaultRegistry()
	decompressor := registry.DetectDecompressor(data)

	if decompressor == nil {
		t.Fatalf("failed to detect gzip format")
	}

	if decompressor.Name() != "gzip" {
		t.Errorf("expected gzip, got %s", decompressor.Name())
	}
}

func TestDetectBzip2MagicNumber(t *testing.T) {
	// Bzip2 magic number: 42 5A 68 (BZh)
	data := []byte{0x42, 0x5A, 0x68, 0x39, 0x00}

	registry := formats.GetDefaultRegistry()
	decompressor := registry.DetectDecompressor(data)

	if decompressor == nil {
		t.Fatalf("failed to detect bzip2 format")
	}

	if decompressor.Name() != "bzip2" {
		t.Errorf("expected bzip2, got %s", decompressor.Name())
	}
}

func TestDetectXZMagicNumber(t *testing.T) {
	// XZ magic number: FD 37 7A 58 5A 00
	data := []byte{0xFD, 0x37, 0x7A, 0x58, 0x5A, 0x00, 0x00}

	registry := formats.GetDefaultRegistry()
	decompressor := registry.DetectDecompressor(data)

	if decompressor == nil {
		t.Fatalf("failed to detect xz format")
	}

	if decompressor.Name() != "xz" {
		t.Errorf("expected xz, got %s", decompressor.Name())
	}
}

func TestDetectCompressMagicNumber(t *testing.T) {
	// Unix compress (.Z) magic number: 1F 9D
	data := []byte{0x1F, 0x9D, 0x90, 0x00}

	registry := formats.GetDefaultRegistry()
	decompressor := registry.DetectDecompressor(data)

	if decompressor == nil {
		t.Fatalf("failed to detect compress format")
	}

	if decompressor.Name() != "compress" {
		t.Errorf("expected compress, got %s", decompressor.Name())
	}
}

func TestDetectTarMagicNumber(t *testing.T) {
	// Tar magic number: "ustar" at offset 257
	data := make([]byte, 512)
	copy(data[257:], []byte{0x75, 0x73, 0x74, 0x61, 0x72}) // "ustar"

	registry := formats.GetDefaultRegistry()
	archiver := registry.DetectArchiver(data)

	if archiver == nil {
		t.Fatalf("failed to detect tar format")
	}

	if archiver.Name() != "tar" {
		t.Errorf("expected tar, got %s", archiver.Name())
	}
}

func TestDetectUnknownFormat(t *testing.T) {
	// Random data that doesn't match any known format
	data := []byte{0x00, 0x00, 0x00, 0x00, 0x00}

	registry := formats.GetDefaultRegistry()
	decompressor := registry.DetectDecompressor(data)
	archiver := registry.DetectArchiver(data)

	if decompressor != nil {
		t.Errorf("expected no decompressor, got %s", decompressor.Name())
	}

	if archiver != nil {
		t.Errorf("expected no archiver, got %s", archiver.Name())
	}
}

func TestRecursiveDecompression(t *testing.T) {
	// Test file with multiple compression layers: .tar.gz.xz.Z
	inputFile := "test_archive.tar.gz.xz.Z"
	outputDir := "test_archive_output"

	// Clean up before test
	os.RemoveAll(outputDir)
	defer os.RemoveAll(outputDir)

	// Unpack the multi-compressed archive
	err := Unpack(context.Background(), inputFile, outputDir)
	if err != nil {
		t.Fatalf("failed to unpack multi-compressed archive: %v", err)
	}

	// Verify the output directory was created
	fileInfo, err := os.Stat(outputDir)
	if err != nil {
		t.Fatalf("output directory %s was not created: %v", outputDir, err)
	}

	if !fileInfo.IsDir() {
		t.Errorf("output %s should be a directory", outputDir)
	}

	// Verify the extracted files exist with correct content
	// Note: The archive is named test_archive.tar.gz.xz.Z, so a subdirectory
	// "test_archive" is created. The tar itself contains test_archive/file*.txt,
	// resulting in test_archive/test_archive/file*.txt
	expectedFiles := map[string]string{
		"test_archive/test_archive/file1.txt": "This is file 1\n",
		"test_archive/test_archive/file2.txt": "This is file 2\n",
	}

	for relPath, expectedContent := range expectedFiles {
		fullPath := filepath.Join(outputDir, relPath)

		// Check file exists
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Errorf("expected file %s does not exist", fullPath)
			continue
		}

		// Verify file content
		content, err := os.ReadFile(fullPath)
		if err != nil {
			t.Errorf("failed to read file %s: %v", fullPath, err)
			continue
		}

		if string(content) != expectedContent {
			t.Errorf("file %s content mismatch.\nExpected: %q\nGot: %q",
				fullPath, expectedContent, string(content))
		}
	}
}

func TestTgzExtensionStripping(t *testing.T) {
	// Test that .tgz extension is properly stripped when creating subdirectory
	inputFile := "bundle.tgz"
	outputDir := t.TempDir()

	// Unpack the .tgz file
	err := Unpack(context.Background(), inputFile, outputDir)
	if err != nil {
		t.Fatalf("failed to unpack .tgz archive: %v", err)
	}

	// The subdirectory should be named "bundle", not "bundle.tgz"
	bundleDir := filepath.Join(outputDir, "bundle")
	if _, err := os.Stat(bundleDir); os.IsNotExist(err) {
		// Check if it incorrectly created bundle.tgz directory
		wrongDir := filepath.Join(outputDir, "bundle.tgz")
		if _, err := os.Stat(wrongDir); err == nil {
			t.Fatalf("extension not stripped: created %s instead of %s", wrongDir, bundleDir)
		}
		t.Fatalf("expected directory %s was not created", bundleDir)
	}

	// Verify extracted content exists (files are inside bundle/ subdirectory)
	expectedFiles := []string{
		"bundle/file1.txt",
		"bundle/file2.txt",
	}

	for _, relPath := range expectedFiles {
		fullPath := filepath.Join(outputDir, relPath)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Errorf("expected file %s does not exist", fullPath)
		}
	}
}

func TestUnpackZipGzFromHTTP(t *testing.T) {
	// Create a test .zip.gz archive in memory
	// This tests the case where we stream decompress gzip, then buffer the ZIP

	// First, create a ZIP archive in memory
	var zipBuf bytes.Buffer
	zipWriter := zip.NewWriter(&zipBuf)

	// Add test files to the ZIP archive
	files := map[string]string{
		"zipfile1.txt":        "Hello from gzipped ZIP file 1\n",
		"zipfile2.txt":        "Hello from gzipped ZIP file 2\n",
		"nested/zipfile3.txt": "Hello from nested gzipped ZIP file 3\n",
	}

	for name, content := range files {
		writer, err := zipWriter.Create(name)
		if err != nil {
			t.Fatalf("failed to create zip entry: %v", err)
		}
		if _, err := writer.Write([]byte(content)); err != nil {
			t.Fatalf("failed to write zip content: %v", err)
		}
	}

	zipWriter.Close()

	// Now gzip the ZIP archive
	var gzipBuf bytes.Buffer
	gzWriter := gzip.NewWriter(&gzipBuf)
	if _, err := gzWriter.Write(zipBuf.Bytes()); err != nil {
		t.Fatalf("failed to gzip the ZIP archive: %v", err)
	}
	gzWriter.Close()

	// Create a test HTTP server that serves the .zip.gz archive
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/gzip")
		w.WriteHeader(http.StatusOK)
		io.Copy(w, bytes.NewReader(gzipBuf.Bytes()))
	}))
	defer server.Close()

	// Create output directory
	outputDir := t.TempDir()

	// Unpack from HTTP - should stream decompress gzip, then buffer ZIP to temp file
	err := Unpack(context.Background(), server.URL, outputDir)
	if err != nil {
		t.Fatalf("failed to unpack .zip.gz from HTTP: %v", err)
	}

	// The subdirectory is named after the URL host:port (e.g., "127.0.0.1:12345")
	// Find the created subdirectory
	entries, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("failed to read output directory: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 subdirectory, got %d", len(entries))
	}
	subdir := filepath.Join(outputDir, entries[0].Name())

	// Verify extracted files
	for name, expectedContent := range files {
		fullPath := filepath.Join(subdir, name)

		// Check file exists
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Errorf("expected file %s does not exist", fullPath)
			continue
		}

		// Verify file content
		content, err := os.ReadFile(fullPath)
		if err != nil {
			t.Errorf("failed to read file %s: %v", fullPath, err)
			continue
		}

		if string(content) != expectedContent {
			t.Errorf("file %s content mismatch.\nExpected: %q\nGot: %q",
				fullPath, expectedContent, string(content))
		}
	}
}

func TestUnpackFromHTTP(t *testing.T) {
	// Create a test tar.gz archive in memory
	var buf bytes.Buffer
	gzWriter := gzip.NewWriter(&buf)
	tarWriter := tar.NewWriter(gzWriter)

	// Add test files to the archive
	files := map[string]string{
		"test_file1.txt":        "Hello from HTTP test file 1\n",
		"test_file2.txt":        "Hello from HTTP test file 2\n",
		"subdir/test_file3.txt": "Hello from HTTP test file 3\n",
	}

	for name, content := range files {
		header := &tar.Header{
			Name: name,
			Mode: 0644,
			Size: int64(len(content)),
		}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatalf("failed to write tar header: %v", err)
		}
		if _, err := tarWriter.Write([]byte(content)); err != nil {
			t.Fatalf("failed to write tar content: %v", err)
		}
	}

	tarWriter.Close()
	gzWriter.Close()

	// Create a test HTTP server that serves the archive
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/gzip")
		w.WriteHeader(http.StatusOK)
		io.Copy(w, bytes.NewReader(buf.Bytes()))
	}))
	defer server.Close()

	// Create output directory
	outputDir := t.TempDir()

	// Unpack from HTTP
	err := Unpack(context.Background(), server.URL, outputDir)
	if err != nil {
		t.Fatalf("failed to unpack from HTTP: %v", err)
	}

	// The subdirectory is named after the URL host:port (e.g., "127.0.0.1:12345")
	// Find the created subdirectory
	entries, err := os.ReadDir(outputDir)
	if err != nil {
		t.Fatalf("failed to read output directory: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 subdirectory, got %d", len(entries))
	}
	subdir := filepath.Join(outputDir, entries[0].Name())

	// Verify extracted files
	for name, expectedContent := range files {
		fullPath := filepath.Join(subdir, name)

		// Check file exists
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Errorf("expected file %s does not exist", fullPath)
			continue
		}

		// Verify file content
		content, err := os.ReadFile(fullPath)
		if err != nil {
			t.Errorf("failed to read file %s: %v", fullPath, err)
			continue
		}

		if string(content) != expectedContent {
			t.Errorf("file %s content mismatch.\nExpected: %q\nGot: %q",
				fullPath, expectedContent, string(content))
		}
	}
}
