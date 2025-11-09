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
	registry.RegisterDecompressor(
		format.NewDecompressor("gzip").
			WithExtensions(".gz", ".gzip").
			WithMagicBytes(0x1f, 0x8b).
			WithDecompressor(ungzip.Extract).
			WithDecompressToFile(ungzip.ExtractToFile),
	)

	registry.RegisterDecompressor(
		format.NewDecompressor("bzip2").
			WithExtensions(".bz2", ".bzip2").
			WithMagicBytes(0x42, 0x5a, 0x68).
			WithDecompressor(unbzip2.Extract).
			WithDecompressToFile(unbzip2.ExtractToFile),
	)

	registry.RegisterDecompressor(
		format.NewDecompressor("xz").
			WithExtensions(".xz").
			WithMagicBytes(0xFD, 0x37, 0x7A, 0x58, 0x5A, 0x00).
			WithDecompressor(unxz.Extract).
			WithDecompressToFile(unxz.ExtractToFile),
	)

	registry.RegisterDecompressor(
		format.NewDecompressor("compress").
			WithExtensions(".Z").
			WithMagicBytes(0x1f, 0x9d).
			WithDecompressor(uncompress.Extract).
			WithDecompressToFile(uncompress.ExtractToFile),
	)

	registry.RegisterDecompressor(
		format.NewDecompressor("lz4").
			WithExtensions(".lz4").
			WithMagicBytes(0x04, 0x22, 0x4D, 0x18).
			WithDecompressor(unlz4.Extract).
			WithDecompressToFile(unlz4.ExtractToFile),
	)

	registry.RegisterDecompressor(
		format.NewDecompressor("zstd").
			WithExtensions(".zst", ".zstd").
			WithMagicBytes(0x28, 0xB5, 0x2F, 0xFD).
			WithDecompressor(unzstd.Extract).
			WithDecompressToFile(unzstd.ExtractToFile),
	)

	// Register archivers
	registry.RegisterArchiver(
		format.NewArchiver("tar").
			WithExtensions(".tar").
			WithMagicNumber([]byte("ustar"), 257).
			WithExtractStream(untar.ExtractStream).
			WithRequiresSeek(false),
	)

	registry.RegisterArchiver(
		format.NewArchiver("zip").
			WithExtensions(".zip").
			WithMagicBytes(0x50, 0x4B, 0x03, 0x04). // PK\x03\x04
			WithMagicBytes(0x50, 0x4B, 0x05, 0x06). // Empty ZIP
			WithExtractFile(unzip.ExtractFile).
			WithExtractStream(unzip.ExtractStream).
			WithRequiresSeek(true),
	)

	registry.RegisterArchiver(
		format.NewArchiver("7z").
			WithExtensions(".7z").
			WithMagicBytes(0x37, 0x7A, 0xBC, 0xAF, 0x27, 0x1C).
			WithExtractFile(un7zip.ExtractFile).
			WithExtractStream(un7zip.ExtractStream).
			WithRequiresSeek(true),
	)

	registry.RegisterArchiver(
		format.NewArchiver("rar").
			WithExtensions(".rar").
			WithMagicBytes(0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x01, 0x00). // RAR 5.0+
			WithMagicBytes(0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x00).       // RAR 1.5-4.x
			WithExtractFile(unrar.ExtractFile).
			WithExtractStream(unrar.ExtractStream).
			WithRequiresSeek(true),
	)
}
