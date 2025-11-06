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

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		// If we can't create the pipe, fall back to Go implementation
		return extractWithGo(stream)
	}

	if err := cmd.Start(); err != nil {
		// If we can't start the command, fall back to Go implementation
		return extractWithGo(stream)
	}

	// Return a reader that wraps the command's stdout
	// The reader will wait for the command to complete when EOF is reached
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
