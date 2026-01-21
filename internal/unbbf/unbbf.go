package unbbf

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"git.sr.ht/~birkedal/unz/internal/formats"
	"git.sr.ht/~birkedal/unz/internal/progress"
)

func init() {
	formats.RegisterFormat(
		formats.NewArchiver("bbf").
			WithExtensions(".bbf").
			WithMagicBytes('B', 'B', 'F', '1'). // BBF1
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithRequiresSeek(true),
	)
}

// BBF Media types
const (
	MediaTypeUnknown = 0x00
	MediaTypeAVIF    = 0x01
	MediaTypePNG     = 0x02
	MediaTypeWEBP    = 0x03
	MediaTypeJXL     = 0x04
	MediaTypeBMP     = 0x05
	MediaTypeGIF     = 0x07
	MediaTypeTIFF    = 0x08
	MediaTypeJPG     = 0x09
)

// Header sizes
const (
	headerSize = 19 // 4 magic + 1 version + 4 flags + 2 headerLen + 8 reserved
	footerSize = 76
)

// bbfHeader represents the BBF file header
type bbfHeader struct {
	Magic     [4]byte
	Version   uint8
	Flags     uint32
	HeaderLen uint16
	Reserved  uint64
}

// bbfAssetEntry represents a single asset in the archive (64 bytes)
type bbfAssetEntry struct {
	Offset        uint64
	Length        uint64
	DecodedLength uint64
	XXH3Hash      uint64
	Type          uint8
	Flags         uint8
	Padding       [6]byte
	Reserved      [3]uint64
}

// bbfPageEntry maps logical page order to assets (8 bytes)
type bbfPageEntry struct {
	AssetIndex uint32
	Flags      uint32
}

// bbfFooter represents the BBF file footer
type bbfFooter struct {
	StringPoolOffset   uint64
	AssetTableOffset   uint64
	AssetCount         uint32
	PageTableOffset    uint64
	PageCount          uint32
	SectionTableOffset uint64
	SectionCount       uint32
	MetaTableOffset    uint64
	KeyCount           uint32
	ExtraOffset        uint64
	IndexHash          uint64
	Magic              [4]byte
}

// mediaTypeToExtension converts BBF media type to file extension
func mediaTypeToExtension(mediaType uint8) string {
	switch mediaType {
	case MediaTypeAVIF:
		return ".avif"
	case MediaTypePNG:
		return ".png"
	case MediaTypeWEBP:
		return ".webp"
	case MediaTypeJXL:
		return ".jxl"
	case MediaTypeBMP:
		return ".bmp"
	case MediaTypeGIF:
		return ".gif"
	case MediaTypeTIFF:
		return ".tiff"
	case MediaTypeJPG:
		return ".jpg"
	default:
		return ".png" // Default to .png for unknown types
	}
}

// ExtractFromReader writes a BBF stream to a temporary file, then extracts it.
// BBF files require seeking because the footer is at the end of the file.
func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	// Create temporary file in OS-appropriate temp directory
	tempFile, err := os.CreateTemp("", "unz-*.bbf")
	if err != nil {
		return fmt.Errorf("could not create temporary file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath) // Clean up temp file when done

	// Write stream to temp file
	if _, err := io.Copy(tempFile, stream); err != nil {
		tempFile.Close()
		return fmt.Errorf("could not write BBF to temporary file: %w", err)
	}
	tempFile.Close()

	// Extract from temp file
	return ExtractFile(targetDirectory, tempPath, reporter)
}

// ExtractFile extracts all pages from a BBF archive
func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	// Ensure target directory exists
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	// Open the file
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("bbf extract: could not open file: %w", err)
	}
	defer file.Close()

	// Get file size
	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("bbf extract: could not stat file: %w", err)
	}
	fileSize := fileInfo.Size()

	// Validate minimum file size
	if fileSize < int64(headerSize+footerSize) {
		return fmt.Errorf("bbf extract: file too small to be valid BBF")
	}

	// Read and validate header
	var header bbfHeader
	if err := binary.Read(file, binary.LittleEndian, &header); err != nil {
		return fmt.Errorf("bbf extract: could not read header: %w", err)
	}

	if string(header.Magic[:]) != "BBF1" {
		return fmt.Errorf("bbf extract: invalid magic number in header")
	}

	// Read footer from end of file
	if _, err := file.Seek(fileSize-footerSize, io.SeekStart); err != nil {
		return fmt.Errorf("bbf extract: could not seek to footer: %w", err)
	}

	var footer bbfFooter
	if err := binary.Read(file, binary.LittleEndian, &footer); err != nil {
		return fmt.Errorf("bbf extract: could not read footer: %w", err)
	}

	if string(footer.Magic[:]) != "BBF1" {
		return fmt.Errorf("bbf extract: invalid magic number in footer")
	}

	// Read asset table
	if _, err := file.Seek(int64(footer.AssetTableOffset), io.SeekStart); err != nil {
		return fmt.Errorf("bbf extract: could not seek to asset table: %w", err)
	}

	assets := make([]bbfAssetEntry, footer.AssetCount)
	for i := uint32(0); i < footer.AssetCount; i++ {
		if err := binary.Read(file, binary.LittleEndian, &assets[i]); err != nil {
			return fmt.Errorf("bbf extract: could not read asset entry %d: %w", i, err)
		}
	}

	// Read page table
	if _, err := file.Seek(int64(footer.PageTableOffset), io.SeekStart); err != nil {
		return fmt.Errorf("bbf extract: could not seek to page table: %w", err)
	}

	pages := make([]bbfPageEntry, footer.PageCount)
	for i := uint32(0); i < footer.PageCount; i++ {
		if err := binary.Read(file, binary.LittleEndian, &pages[i]); err != nil {
			return fmt.Errorf("bbf extract: could not read page entry %d: %w", i, err)
		}
	}

	// Calculate total size for progress reporting
	var totalSize int64
	for _, page := range pages {
		if page.AssetIndex < uint32(len(assets)) {
			totalSize += int64(assets[page.AssetIndex].Length)
		}
	}

	if reporter != nil {
		reporter.SetTotal(totalSize)
	}

	var currentProgress int64

	// Extract each page
	for i, page := range pages {
		if page.AssetIndex >= uint32(len(assets)) {
			return fmt.Errorf("bbf extract: page %d references invalid asset index %d", i, page.AssetIndex)
		}

		asset := assets[page.AssetIndex]
		ext := mediaTypeToExtension(asset.Type)
		outputName := fmt.Sprintf("p%d%s", i+1, ext)

		if reporter != nil {
			reporter.SetFile(outputName)
		}

		outputPath := filepath.Join(targetDirectory, outputName)

		// Read asset data
		if _, err := file.Seek(int64(asset.Offset), io.SeekStart); err != nil {
			return fmt.Errorf("bbf extract: could not seek to asset data: %w", err)
		}

		// Create output file
		outputFile, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("bbf extract: could not create output file %s: %w", outputPath, err)
		}

		// Copy asset data to output file
		var written int64
		if reporter != nil {
			writer := progress.NewWriter(outputFile, reporter, &currentProgress)
			written, err = io.CopyN(writer, file, int64(asset.Length))
		} else {
			written, err = io.CopyN(outputFile, file, int64(asset.Length))
		}

		outputFile.Close()

		if err != nil {
			return fmt.Errorf("bbf extract: could not write asset data: %w", err)
		}

		if written != int64(asset.Length) {
			return fmt.Errorf("bbf extract: incomplete write for page %d", i)
		}
	}

	return nil
}
