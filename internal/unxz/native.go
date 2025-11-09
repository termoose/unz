package unxz

import (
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

	// Get stdout pipe for streaming decompression
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return extractWithGo(stream)
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		return extractWithGo(stream)
	}

	// Return a custom reader that properly manages the command lifecycle
	return &xzCommandReader{
		stdout: stdout,
		cmd:    cmd,
	}, nil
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
