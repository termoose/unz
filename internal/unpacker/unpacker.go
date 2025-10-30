package unpacker

import (
	"io"
)

type Extractor interface {
	Extract(io.Reader)
	ExtractFile(string, io.Reader)
}

func Unpack(input, output string) error {
	// extensions := getAllExtensions(input)

	return nil
}
