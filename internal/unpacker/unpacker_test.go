package unpacker

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDetectGzipMagicNumber(t *testing.T) {
	// Gzip magic number: 1F 8B
	data := []byte{0x1F, 0x8B, 0x08, 0x00, 0x00}
	reader := bytes.NewReader(data)

	fileType, _, err := detectFileType(reader)
	if err != nil {
		t.Fatalf("failed to detect file type: %v", err)
	}

	if fileType != FileTypeGzip {
		t.Errorf("expected FileTypeGzip, got %v", fileType)
	}
}

func TestDetectBzip2MagicNumber(t *testing.T) {
	// Bzip2 magic number: 42 5A 68 (BZh)
	data := []byte{0x42, 0x5A, 0x68, 0x39, 0x00}
	reader := bytes.NewReader(data)

	fileType, _, err := detectFileType(reader)
	if err != nil {
		t.Fatalf("failed to detect file type: %v", err)
	}

	if fileType != FileTypeBzip2 {
		t.Errorf("expected FileTypeBzip2, got %v", fileType)
	}
}

func TestDetectXZMagicNumber(t *testing.T) {
	// XZ magic number: FD 37 7A 58 5A 00
	data := []byte{0xFD, 0x37, 0x7A, 0x58, 0x5A, 0x00, 0x00}
	reader := bytes.NewReader(data)

	fileType, _, err := detectFileType(reader)
	if err != nil {
		t.Fatalf("failed to detect file type: %v", err)
	}

	if fileType != FileTypeXZ {
		t.Errorf("expected FileTypeXZ, got %v", fileType)
	}
}

func TestDetectCompressMagicNumber(t *testing.T) {
	// Unix compress (.Z) magic number: 1F 9D
	data := []byte{0x1F, 0x9D, 0x90, 0x00}
	reader := bytes.NewReader(data)

	fileType, _, err := detectFileType(reader)
	if err != nil {
		t.Fatalf("failed to detect file type: %v", err)
	}

	if fileType != FileTypeCompress {
		t.Errorf("expected FileTypeCompress, got %v", fileType)
	}
}

func TestDetectTarMagicNumber(t *testing.T) {
	// Tar magic number: "ustar" at offset 257
	data := make([]byte, 512)
	copy(data[257:], []byte{0x75, 0x73, 0x74, 0x61, 0x72}) // "ustar"
	reader := bytes.NewReader(data)

	fileType, _, err := detectFileType(reader)
	if err != nil {
		t.Fatalf("failed to detect file type: %v", err)
	}

	if fileType != FileTypeTar {
		t.Errorf("expected FileTypeTar, got %v", fileType)
	}
}

func TestDetectUnknownFormat(t *testing.T) {
	// Random data that doesn't match any known format
	data := []byte{0x00, 0x00, 0x00, 0x00, 0x00}
	reader := bytes.NewReader(data)

	fileType, _, err := detectFileType(reader)
	if err != nil {
		t.Fatalf("failed to detect file type: %v", err)
	}

	if fileType != FileTypeUnknown {
		t.Errorf("expected FileTypeUnknown, got %v", fileType)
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
	err := Unpack(inputFile, outputDir, false)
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
	expectedFiles := map[string]string{
		"test_archive/file1.txt": "This is file 1\n",
		"test_archive/file2.txt": "This is file 2\n",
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
	err := Unpack(server.URL, outputDir, false)
	if err != nil {
		t.Fatalf("failed to unpack .zip.gz from HTTP: %v", err)
	}

	// Verify extracted files
	for name, expectedContent := range files {
		fullPath := filepath.Join(outputDir, name)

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
	err := Unpack(server.URL, outputDir, false)
	if err != nil {
		t.Fatalf("failed to unpack from HTTP: %v", err)
	}

	// Verify extracted files
	for name, expectedContent := range files {
		fullPath := filepath.Join(outputDir, name)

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
