package formats

import (
	"context"
	"io"
)

// decompressor is a generic implementation of the Decompressor interface
// that delegates to provided functions
type decompressor struct {
	formatBase
	decompressFunc   func(context.Context, io.Reader) (io.Reader, error)
	decompressToFile func(context.Context, string, io.Reader) error
}

// Ensure decompressor implements Decompressor
var _ Decompressor = (*decompressor)(nil)

func (d *decompressor) Decompress(ctx context.Context, stream io.Reader) (io.Reader, error) {
	return d.decompressFunc(ctx, stream)
}

func (d *decompressor) DecompressToFile(ctx context.Context, targetFile string, stream io.Reader) error {
	return d.decompressToFile(ctx, targetFile, stream)
}

// NewDecompressor creates a new Decompressor with builder methods
func NewDecompressor(name string) *decompressor {
	return &decompressor{
		formatBase: formatBase{
			name: name,
		},
	}
}

// WithExtensions sets the file extensions for this decompressor
func (d *decompressor) WithExtensions(extensions ...string) *decompressor {
	d.extensions = extensions
	return d
}

// WithMagicBytes adds a magic number at offset 0
func (d *decompressor) WithMagicBytes(bytes ...byte) *decompressor {
	d.magicNumbers = append(d.magicNumbers, MagicNumber{Bytes: bytes, Offset: 0})
	return d
}

// WithMagicNumber adds a magic number at a specific offset
func (d *decompressor) WithMagicNumber(bytes []byte, offset int) *decompressor {
	d.magicNumbers = append(d.magicNumbers, MagicNumber{Bytes: bytes, Offset: offset})
	return d
}

// WithDecompressor sets the decompression function
func (d *decompressor) WithDecompressor(fn func(context.Context, io.Reader) (io.Reader, error)) *decompressor {
	d.decompressFunc = fn
	return d
}

// WithDecompressToFile sets the decompress-to-file function
func (d *decompressor) WithDecompressToFile(fn func(context.Context, string, io.Reader) error) *decompressor {
	d.decompressToFile = fn
	return d
}
