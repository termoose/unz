package unpacker

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
)

func Unpack(input, output string, parallel bool) error {
	if isURL(input) {
		return unpackHTTP(input, output, parallel)
	}
	return unpackFile(input, output, parallel)
}

func unpackFile(input, output string, parallel bool) error {
	fileHandle, err := os.Open(input)
	if err != nil {
		return fmt.Errorf("could not open file %s: %w", input, err)
	}
	defer fileHandle.Close()

	return unpackStream(fileHandle, output, input, true, parallel) // Files support seeking
}

func unpackHTTP(input, output string, parallel bool) error {
	resp, err := http.Get(input)
	if err != nil {
		return fmt.Errorf("could not fetch URL %s: %w", input, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP request failed with status: %s", resp.Status)
	}

	return unpackStream(resp.Body, output, input, false, parallel) // HTTP streams cannot seek
}

func isURL(input string) bool {
	u, err := url.Parse(input)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}
