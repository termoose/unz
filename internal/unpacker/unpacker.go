package unpacker

import (
	"fmt"
	"os"
)

func Unpack(input, output string) error {
	fileHandle, err := os.Open(input)
	if err != nil {
		return fmt.Errorf("could not open file %s: %w", input, err)
	}
	defer fileHandle.Close()

	return unpackStream(fileHandle, output, input)
}
