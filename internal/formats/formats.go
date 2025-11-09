package formats

import (
	"git.sr.ht/~birkedal/unz/internal/format"
	"git.sr.ht/~birkedal/unz/internal/un7zip"
	"git.sr.ht/~birkedal/unz/internal/unbzip2"
	"git.sr.ht/~birkedal/unz/internal/uncompress"
	"git.sr.ht/~birkedal/unz/internal/ungzip"
	"git.sr.ht/~birkedal/unz/internal/unlz4"
	"git.sr.ht/~birkedal/unz/internal/unrar"
	"git.sr.ht/~birkedal/unz/internal/untar"
	"git.sr.ht/~birkedal/unz/internal/unxz"
	"git.sr.ht/~birkedal/unz/internal/unzip"
	"git.sr.ht/~birkedal/unz/internal/unzstd"
)

// Register all supported formats with the default registry
func init() {
	registry := format.GetDefaultRegistry()

	// Register decompressors
	registry.RegisterDecompressor(ungzip.NewGzipFormat())
	registry.RegisterDecompressor(unbzip2.NewBzip2Format())
	registry.RegisterDecompressor(unxz.NewXZFormat())
	registry.RegisterDecompressor(uncompress.NewCompressFormat())
	registry.RegisterDecompressor(unlz4.NewLZ4Format())
	registry.RegisterDecompressor(unzstd.NewZstdFormat())

	// Register archivers
	registry.RegisterArchiver(untar.NewTarFormat())
	registry.RegisterArchiver(unzip.NewZipFormat())
	registry.RegisterArchiver(un7zip.NewSevenZipFormat())
	registry.RegisterArchiver(unrar.NewRarFormat())
}
