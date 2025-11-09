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
	FileTypeZstd     // Zstandard
	FileTypeLZ4      // LZ4
	FileTypeTar
	FileTypeZip
	FileType7z
	FileTypeRAR
)

// fileTypeExtensions maps FileType to their common file extensions
var fileTypeExtensions = map[FileType][]string{
	FileTypeGzip:     {".gz", ".gzip"},
	FileTypeBzip2:    {".bz2", ".bzip2"},
	FileTypeXZ:       {".xz"},
	FileTypeCompress: {".Z"},
	FileTypeZstd:     {".zst", ".zstd"},
	FileTypeLZ4:      {".lz4"},
	FileTypeTar:      {".tar"},
	FileTypeZip:      {".zip"},
	FileType7z:       {".7z"},
	FileTypeRAR:      {".rar"},
}

var (
	magicGzip     = []byte{0x1F, 0x8B}
	magicBzip2    = []byte{0x42, 0x5A, 0x68} // "BZh"
	magicXZ       = []byte{0xFD, 0x37, 0x7A, 0x58, 0x5A, 0x00}
	magicCompress = []byte{0x1F, 0x9D}
	magicZstd     = []byte{0x28, 0xB5, 0x2F, 0xFD}             // Zstandard frame
	magicLZ4      = []byte{0x04, 0x22, 0x4D, 0x18}             // LZ4 frame
	magicTar      = []byte{0x75, 0x73, 0x74, 0x61, 0x72}       // "ustar" at offset 257
	magicZip      = []byte{0x50, 0x4B, 0x03, 0x04}             // "PK\x03\x04"
	magic7z       = []byte{0x37, 0x7A, 0xBC, 0xAF, 0x27, 0x1C} // 7z signature
	magicRAR      = []byte{0x52, 0x61, 0x72, 0x21, 0x1A, 0x07} // RAR signature "Rar!\x1A\x07"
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

	if n >= len(magicZstd) && bytes.Equal(buffer[:len(magicZstd)], magicZstd) {
		return FileTypeZstd, newReader, nil
	}

	if n >= len(magicLZ4) && bytes.Equal(buffer[:len(magicLZ4)], magicLZ4) {
		return FileTypeLZ4, newReader, nil
	}

	if n >= len(magicZip) && bytes.Equal(buffer[:len(magicZip)], magicZip) {
		return FileTypeZip, newReader, nil
	}

	if n >= len(magic7z) && bytes.Equal(buffer[:len(magic7z)], magic7z) {
		return FileType7z, newReader, nil
	}

	if n >= len(magicRAR) && bytes.Equal(buffer[:len(magicRAR)], magicRAR) {
		return FileTypeRAR, newReader, nil
	}

	// Check tar format (magic at offset 257)
	tarOffset := 257
	if n >= tarOffset+len(magicTar) && bytes.Equal(buffer[tarOffset:tarOffset+len(magicTar)], magicTar) {
		return FileTypeTar, newReader, nil
	}

	return FileTypeUnknown, newReader, nil
}
