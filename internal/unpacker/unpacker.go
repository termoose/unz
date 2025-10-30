package unpacker

import (
	"fmt"
	"io"
	"os"

	"git.sr.ht/~birkedal/pux/internal/ungzip"
	"git.sr.ht/~birkedal/pux/internal/untar"
	"git.sr.ht/~birkedal/pux/internal/unxz"
)

type Extractor interface {
	Extract(io.Reader)
	ExtractFile(string, io.Reader)
}

func Unpack(input, output string) error {
	fileHandle, err := os.Open(input)
	if err != nil {
		return fmt.Errorf("could not open file %s: %w", input, err)
	}

	extPart := getExtensionPart(input)
	switch extPart {
	case "tar.gz.xz":
		xz, _ := unxz.Extract(fileHandle)
		gz, _ := ungzip.Extract(xz)
		untar.ExtractFile(output, gz)
	}

	return nil
}
