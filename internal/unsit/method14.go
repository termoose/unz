package unsit

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
)

// Method 14: Deflate compression (standard zlib/flate)

func decompressMethod14(data []byte, uncompLen int) ([]byte, error) {
	if len(data) == 0 {
		return []byte{}, nil
	}

	reader := flate.NewReader(bytes.NewReader(data))
	defer reader.Close()

	output := make([]byte, 0, uncompLen)
	buf := make([]byte, 32*1024)

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			output = append(output, buf[:n]...)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("deflate decompression error: %w", err)
		}
		if len(output) >= uncompLen {
			break
		}
	}

	return output, nil
}
