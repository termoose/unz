package un7zip

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"git.sr.ht/~birkedal/unz/internal/progress"
	"github.com/bodgit/sevenzip"
)

func TestExtractFile(t *testing.T) {
	// Create test archive file
	testArchive := "test_archive.7z"
	if !createTestArchive(t, testArchive) {
		t.Skip("Cannot create test archive - 7z command not available")
	}
	defer os.Remove(testArchive)

	targetDir := "test_output"
	defer os.RemoveAll(targetDir)

	err := ExtractFromPath(targetDir, testArchive, nil)
	if err != nil {
		t.Fatalf("error extracting 7z: %s", err)
	}

	// Verify target directory was created
	info, err := os.Stat(targetDir)
	if err != nil {
		t.Fatalf("could not find stats for %s: %s", targetDir, err)
	}

	if !info.IsDir() {
		t.Errorf("error creating target directory!")
	}

	// Verify extracted file exists
	fileInfo, err := os.Stat(filepath.Join(targetDir, "test_archive/file1.txt"))
	if err != nil {
		t.Fatalf("extracted file not found: %s", err)
	}

	if fileInfo.IsDir() {
		t.Errorf("file1.txt should not be a directory")
	}

	// Verify file content
	content, err := os.ReadFile(filepath.Join(targetDir, "test_archive/file1.txt"))
	if err != nil {
		t.Fatalf("could not read extracted file: %s", err)
	}

	expected := "content1\n"
	if string(content) != expected {
		t.Errorf("file content = %q, want %q", string(content), expected)
	}

	// Verify nested file exists
	nestedFile, err := os.Stat(filepath.Join(targetDir, "test_archive/folder/file2.txt"))
	if err != nil {
		t.Fatalf("nested file not found: %s", err)
	}

	if nestedFile.IsDir() {
		t.Errorf("file2.txt should not be a directory")
	}

	// Verify nested file content
	content2, err := os.ReadFile(filepath.Join(targetDir, "test_archive/folder/file2.txt"))
	if err != nil {
		t.Fatalf("could not read nested file: %s", err)
	}

	expected2 := "content2\n"
	if string(content2) != expected2 {
		t.Errorf("file content = %q, want %q", string(content2), expected2)
	}
}

func TestExtractStream(t *testing.T) {
	// Create test archive file first
	testArchive := "test_archive_stream.7z"
	if !createTestArchive(t, testArchive) {
		t.Skip("Cannot create test archive - 7z command not available")
	}
	defer os.Remove(testArchive)

	// Read archive into memory
	archiveData, err := os.ReadFile(testArchive)
	if err != nil {
		t.Fatalf("could not read test archive: %s", err)
	}

	stream := bytes.NewReader(archiveData)

	targetDir := "test_stream_output"
	defer os.RemoveAll(targetDir)

	err = ExtractFromReader(targetDir, stream, nil)
	if err != nil {
		t.Fatalf("error extracting 7z from stream: %s", err)
	}

	// Verify extraction worked
	fileInfo, err := os.Stat(filepath.Join(targetDir, "test_archive/file1.txt"))
	if err != nil {
		t.Fatalf("extracted file not found: %s", err)
	}

	if fileInfo.IsDir() {
		t.Errorf("file1.txt should not be a directory")
	}
}

func TestOpenReader(t *testing.T) {
	// Test that we can open a 7z file using the library
	testArchive := "test_archive_open.7z"
	if !createTestArchive(t, testArchive) {
		t.Skip("Cannot create test archive - 7z command not available")
	}
	defer os.Remove(testArchive)

	r, err := sevenzip.OpenReader(testArchive)
	if err != nil {
		t.Fatalf("could not open 7z archive: %s", err)
	}
	defer r.Close()

	if len(r.File) == 0 {
		t.Error("archive should contain files")
	}
}

// createTestArchive creates a test 7z archive using an external tool
// Returns true if successful, false if tool not available
func createTestArchive(t *testing.T, filename string) bool {
	t.Helper()

	// Check if 7z or 7za command is available
	var cmd *exec.Cmd
	if _, err := exec.LookPath("7zz"); err == nil {
		cmd = exec.Command("7zz", "a", "-y", filename, "test_archive")
	} else if _, err := exec.LookPath("7za"); err == nil {
		cmd = exec.Command("7za", "a", "-y", filename, "test_archive")
	} else {
		// Try to create using zip as a fallback (won't test 7z specifically but tests code paths)
		return createZipAsTest(t, filename)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("Failed to create test archive: %s\nOutput: %s", err, output)
		return false
	}

	return true
}

// createZipAsTest creates a simple archive for basic testing when 7z isn't available
// This won't be a real 7z file but helps test other code paths
func createZipAsTest(t *testing.T, filename string) bool {
	t.Helper()

	// For now, just return false and skip the test
	// In the future, we could potentially convert a ZIP to use for basic testing
	return false
}

func TestProgressWriter(t *testing.T) {
	// Test the progress writer directly
	var buf bytes.Buffer
	var currentProgress int64

	writer := progress.NewWriter(&buf, &mockReporter{current: &currentProgress}, &currentProgress)

	data := []byte("test data")
	n, err := writer.Write(data)
	if err != nil {
		t.Fatalf("Write failed: %s", err)
	}

	if n != len(data) {
		t.Errorf("Write returned %d, want %d", n, len(data))
	}

	if currentProgress != int64(len(data)) {
		t.Errorf("Progress = %d, want %d", currentProgress, len(data))
	}

	if buf.String() != string(data) {
		t.Errorf("Buffer = %q, want %q", buf.String(), string(data))
	}
}

// mockReporter is a simple mock for testing
type mockReporter struct {
	current *int64
}

func (m *mockReporter) SetDownloadingAndExtracting() {}
func (m *mockReporter) SetExtracting()               {}
func (m *mockReporter) SetTotal(total int64)         {}
func (m *mockReporter) SetCurrent(current int64) {
	*m.current = current
}
func (m *mockReporter) SetFile(filename string) {}
func (m *mockReporter) Done()                   {}
