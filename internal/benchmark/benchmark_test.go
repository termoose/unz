package benchmark

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"git.sr.ht/~birkedal/unz/internal/ungzip"
	"git.sr.ht/~birkedal/unz/internal/untar"
)

// Test data sizes for benchmarking
const (
	smallSize  = 1 * 1024 * 1024   // 1MB
	mediumSize = 10 * 1024 * 1024  // 10MB
	largeSize  = 100 * 1024 * 1024 // 100MB
)

// generateTestData creates compressible test data of the specified size
func generateTestData(size int) []byte {
	data := make([]byte, size)
	// Create somewhat compressible data (repeating pattern with some variation)
	pattern := []byte("The quick brown fox jumps over the lazy dog. ")
	for i := 0; i < size; i++ {
		data[i] = pattern[i%len(pattern)]
		// Add some variation every 1KB
		if i%1024 == 0 {
			data[i] = byte(i % 256)
		}
	}
	return data
}

// createGzipData creates gzip-compressed data from the input
func createGzipData(data []byte) []byte {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	w.Write(data)
	w.Close()
	return buf.Bytes()
}

// createTarData creates a tar archive containing files with the given data
func createTarData(data []byte, numFiles int) []byte {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	fileSize := len(data) / numFiles
	for i := 0; i < numFiles; i++ {
		start := i * fileSize
		end := start + fileSize
		if i == numFiles-1 {
			end = len(data)
		}
		fileData := data[start:end]

		hdr := &tar.Header{
			Name: filepath.Join("dir", "file"+string(rune('0'+i%10))+".txt"),
			Mode: 0644,
			Size: int64(len(fileData)),
		}
		tw.WriteHeader(hdr)
		tw.Write(fileData)
	}
	tw.Close()
	return buf.Bytes()
}

// createTarGzData creates a gzip-compressed tar archive
func createTarGzData(data []byte, numFiles int) []byte {
	tarData := createTarData(data, numFiles)
	return createGzipData(tarData)
}

// ============================================================================
// Gzip Benchmarks
// ============================================================================

func BenchmarkGunzip_Go_1MB(b *testing.B) {
	benchmarkGunzipGo(b, smallSize)
}

func BenchmarkGunzip_Go_10MB(b *testing.B) {
	benchmarkGunzipGo(b, mediumSize)
}

func BenchmarkGunzip_Go_100MB(b *testing.B) {
	benchmarkGunzipGo(b, largeSize)
}

func BenchmarkGunzip_System_1MB(b *testing.B) {
	benchmarkGunzipSystem(b, smallSize)
}

func BenchmarkGunzip_System_10MB(b *testing.B) {
	benchmarkGunzipSystem(b, mediumSize)
}

func BenchmarkGunzip_System_100MB(b *testing.B) {
	benchmarkGunzipSystem(b, largeSize)
}

func benchmarkGunzipGo(b *testing.B, size int) {
	data := generateTestData(size)
	gzipData := createGzipData(data)

	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		reader, err := ungzip.Extract(context.Background(), bytes.NewReader(gzipData))
		if err != nil {
			b.Fatal(err)
		}
		_, err = io.Copy(io.Discard, reader)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkGunzipSystem(b *testing.B, size int) {
	data := generateTestData(size)
	gzipData := createGzipData(data)

	// Write to temp file
	tmpFile, err := os.CreateTemp("", "bench-*.gz")
	if err != nil {
		b.Fatal(err)
	}
	tmpFile.Write(gzipData)
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	// Check if gzip command exists
	if _, err := exec.LookPath("gzip"); err != nil {
		b.Skip("gzip command not found")
	}

	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		cmd := exec.Command("gzip", "-d", "-c", tmpFile.Name())
		cmd.Stdout = io.Discard
		if err := cmd.Run(); err != nil {
			b.Fatal(err)
		}
	}
}

// ============================================================================
// Tar Benchmarks
// ============================================================================

func BenchmarkTar_Go_1MB(b *testing.B) {
	benchmarkTarGo(b, smallSize, 10)
}

func BenchmarkTar_Go_10MB(b *testing.B) {
	benchmarkTarGo(b, mediumSize, 100)
}

func BenchmarkTar_Go_100MB(b *testing.B) {
	benchmarkTarGo(b, largeSize, 1000)
}

func BenchmarkTar_System_1MB(b *testing.B) {
	benchmarkTarSystem(b, smallSize, 10)
}

func BenchmarkTar_System_10MB(b *testing.B) {
	benchmarkTarSystem(b, mediumSize, 100)
}

func BenchmarkTar_System_100MB(b *testing.B) {
	benchmarkTarSystem(b, largeSize, 1000)
}

func benchmarkTarGo(b *testing.B, size int, numFiles int) {
	data := generateTestData(size)
	tarData := createTarData(data, numFiles)

	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		tmpDir, err := os.MkdirTemp("", "bench-tar-go-*")
		if err != nil {
			b.Fatal(err)
		}

		err = untar.ExtractFromReader(tmpDir, bytes.NewReader(tarData), nil)
		if err != nil {
			os.RemoveAll(tmpDir)
			b.Fatal(err)
		}

		os.RemoveAll(tmpDir)
	}
}

func benchmarkTarSystem(b *testing.B, size int, numFiles int) {
	data := generateTestData(size)
	tarData := createTarData(data, numFiles)

	// Write to temp file
	tmpFile, err := os.CreateTemp("", "bench-*.tar")
	if err != nil {
		b.Fatal(err)
	}
	tmpFile.Write(tarData)
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	// Check if tar command exists
	if _, err := exec.LookPath("tar"); err != nil {
		b.Skip("tar command not found")
	}

	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		tmpDir, err := os.MkdirTemp("", "bench-tar-sys-*")
		if err != nil {
			b.Fatal(err)
		}

		cmd := exec.Command("tar", "-xf", tmpFile.Name(), "-C", tmpDir)
		if err := cmd.Run(); err != nil {
			os.RemoveAll(tmpDir)
			b.Fatal(err)
		}

		os.RemoveAll(tmpDir)
	}
}

// ============================================================================
// Combined Tar.gz Benchmarks (end-to-end)
// ============================================================================

func BenchmarkTarGz_Go_1MB(b *testing.B) {
	benchmarkTarGzGo(b, smallSize, 10)
}

func BenchmarkTarGz_Go_10MB(b *testing.B) {
	benchmarkTarGzGo(b, mediumSize, 100)
}

func BenchmarkTarGz_Go_100MB(b *testing.B) {
	benchmarkTarGzGo(b, largeSize, 1000)
}

func BenchmarkTarGz_System_1MB(b *testing.B) {
	benchmarkTarGzSystem(b, smallSize, 10)
}

func BenchmarkTarGz_System_10MB(b *testing.B) {
	benchmarkTarGzSystem(b, mediumSize, 100)
}

func BenchmarkTarGz_System_100MB(b *testing.B) {
	benchmarkTarGzSystem(b, largeSize, 1000)
}

func benchmarkTarGzGo(b *testing.B, size int, numFiles int) {
	data := generateTestData(size)
	tarGzData := createTarGzData(data, numFiles)

	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		tmpDir, err := os.MkdirTemp("", "bench-targz-go-*")
		if err != nil {
			b.Fatal(err)
		}

		// Decompress
		gzReader, err := ungzip.Extract(context.Background(), bytes.NewReader(tarGzData))
		if err != nil {
			os.RemoveAll(tmpDir)
			b.Fatal(err)
		}

		// Extract tar
		err = untar.ExtractFromReader(tmpDir, gzReader, nil)
		if err != nil {
			os.RemoveAll(tmpDir)
			b.Fatal(err)
		}

		os.RemoveAll(tmpDir)
	}
}

func benchmarkTarGzSystem(b *testing.B, size int, numFiles int) {
	data := generateTestData(size)
	tarGzData := createTarGzData(data, numFiles)

	// Write to temp file
	tmpFile, err := os.CreateTemp("", "bench-*.tar.gz")
	if err != nil {
		b.Fatal(err)
	}
	tmpFile.Write(tarGzData)
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	// Check if tar command exists
	if _, err := exec.LookPath("tar"); err != nil {
		b.Skip("tar command not found")
	}

	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		tmpDir, err := os.MkdirTemp("", "bench-targz-sys-*")
		if err != nil {
			b.Fatal(err)
		}

		cmd := exec.Command("tar", "-xzf", tmpFile.Name(), "-C", tmpDir)
		if err := cmd.Run(); err != nil {
			os.RemoveAll(tmpDir)
			b.Fatal(err)
		}

		os.RemoveAll(tmpDir)
	}
}
