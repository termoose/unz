package unpacker

import (
	"bytes"
	"io"
)

type FileType int

const (
	FileTypeUnknown FileType = iota
	FileTypeGzip
	FileTypeBzip2
	FileTypeXZ
	FileTypeCompress // Unix compress .Z
	FileTypeTar
	FileTypeZip
)

var (
	magicGzip     = []byte{0x1F, 0x8B}
	magicBzip2    = []byte{0x42, 0x5A, 0x68} // "BZh"
	magicXZ       = []byte{0xFD, 0x37, 0x7A, 0x58, 0x5A, 0x00}
	magicCompress = []byte{0x1F, 0x9D}
	magicTar      = []byte{0x75, 0x73, 0x74, 0x61, 0x72} // "ustar" at offset 257
	magicZip      = []byte{0x50, 0x4B, 0x03, 0x04}       // "PK\x03\x04"
)

// detectFileType reads the magic number from a stream and returns the file type.
// It returns a new reader that includes the already-read bytes.
func detectFileType(stream io.Reader) (FileType, io.Reader, error) {
	// We need to read enough bytes to detect any format
	// Max needed: 262 bytes for tar (257 offset + 5 bytes for "ustar")
	buffer := make([]byte, 512)
	n, err := io.ReadFull(stream, buffer)
	if err != nil && err != io.ErrUnexpectedEOF {
		return FileTypeUnknown, nil, err
	}

	// Create a new reader that includes the buffered data
	newReader := io.MultiReader(bytes.NewReader(buffer[:n]), stream)

	// Check compression formats first (at offset 0)
	if n >= len(magicXZ) && bytes.Equal(buffer[:len(magicXZ)], magicXZ) {
		return FileTypeXZ, newReader, nil
	}

	if n >= len(magicGzip) && bytes.Equal(buffer[:len(magicGzip)], magicGzip) {
		return FileTypeGzip, newReader, nil
	}

	if n >= len(magicBzip2) && bytes.Equal(buffer[:len(magicBzip2)], magicBzip2) {
		return FileTypeBzip2, newReader, nil
	}

	if n >= len(magicCompress) && bytes.Equal(buffer[:len(magicCompress)], magicCompress) {
		return FileTypeCompress, newReader, nil
	}

	if n >= len(magicZip) && bytes.Equal(buffer[:len(magicZip)], magicZip) {
		return FileTypeZip, newReader, nil
	}

	// Check tar format (magic at offset 257)
	tarOffset := 257
	if n >= tarOffset+len(magicTar) && bytes.Equal(buffer[tarOffset:tarOffset+len(magicTar)], magicTar) {
		return FileTypeTar, newReader, nil
	}

	return FileTypeUnknown, newReader, nil
}
