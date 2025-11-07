package unxz

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// extractWithNative uses the system's xz command for decompression
func extractWithNative(stream io.Reader, xzPath string) (io.Reader, error) {
	cmd := exec.Command(xzPath, "-d", "-c")
	cmd.Stdin = stream
	cmd.Stderr = os.Stderr // Show any error messages

	// Use Output() to read all data at once and wait for command completion
	// This avoids pipe issues when the stream is re-read for file type detection
	output, err := cmd.Output()
	if err != nil {
		// If command fails, fall back to Go implementation
		return extractWithGo(stream)
	}

	// Return a bytes reader with the decompressed data
	return bytes.NewReader(output), nil
}

// xzCommandReader wraps the output of the xz command and ensures proper cleanup
type xzCommandReader struct {
	stdout io.ReadCloser
	cmd    *exec.Cmd
}

func (r *xzCommandReader) Read(p []byte) (n int, err error) {
	n, err = r.stdout.Read(p)

	// If we've reached EOF, wait for the command to complete
	if err == io.EOF {
		if waitErr := r.cmd.Wait(); waitErr != nil {
			// If the command failed, return that error instead
			return n, fmt.Errorf("xz command failed: %w", waitErr)
		}
	}

	return n, err
}

func (r *xzCommandReader) Close() error {
	// Close stdout first
	if err := r.stdout.Close(); err != nil {
		return err
	}

	// Wait for command to finish (or kill it if still running)
	if r.cmd.Process != nil {
		// Try to wait, but don't block forever
		r.cmd.Wait()
	}

	return nil
}
