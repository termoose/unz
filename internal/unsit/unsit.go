package unsit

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
		formats.NewArchiver("sit").
			WithExtensions(".sit").
			WithMagicBytes(0x53, 0x74, 0x75, 0x66, 0x66, 0x49, 0x74, 0x20). // "StuffIt "
			WithMagicBytes(0x53, 0x49, 0x54, 0x21).                         // "SIT!" (classic format)
			WithExtractFile(ExtractFile).
			WithExtractStream(ExtractFromReader).
			WithRequiresSeek(true),
	)
}

// ExtractFromReader writes a StuffIt stream to a temporary file, then extracts it.
// StuffIt files require seeking so cannot be streamed directly.
func ExtractFromReader(targetDirectory string, stream io.Reader, reporter progress.Reporter) error {
	tempFile, err := os.CreateTemp("", "unz-*.sit")
	if err != nil {
		return fmt.Errorf("could not create temporary file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	if _, err := io.Copy(tempFile, stream); err != nil {
		tempFile.Close()
		return fmt.Errorf("could not write StuffIt to temporary file: %w", err)
	}
	tempFile.Close()

	return ExtractFile(targetDirectory, tempPath, reporter)
}

func ExtractFile(targetDirectory string, filename string, reporter progress.Reporter) error {
	if err := os.MkdirAll(targetDirectory, 0755); err != nil {
		return fmt.Errorf("could not create target directory %s: %w", targetDirectory, err)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("could not read file: %w", err)
	}

	archive, err := parseArchive(data)
	if err != nil {
		return fmt.Errorf("could not parse StuffIt archive: %w", err)
	}

	// Calculate total size for progress
	var totalSize int64
	for _, entry := range archive.entries {
		if !entry.isFolder {
			totalSize += int64(entry.dataUlen)
		}
	}

	if reporter != nil {
		reporter.SetTotal(totalSize)
	}

	var currentProgress int64

	for _, entry := range archive.entries {
		if reporter != nil {
			reporter.SetFile(entry.name)
		}

		targetPath, err := formats.ValidatePath(targetDirectory, entry.name)
		if err != nil {
			return fmt.Errorf("unsafe path in archive %q: %w", entry.name, err)
		}

		if entry.isFolder {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return fmt.Errorf("could not create directory %s: %w", targetPath, err)
			}
			continue
		}

		// Ensure parent directory exists
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return fmt.Errorf("could not create parent directory for %s: %w", targetPath, err)
		}

		// Decompress data fork
		decompressed, err := decompress(entry.dataFork, entry.dataMethod, int(entry.dataUlen), entry.format)
		if err != nil {
			return fmt.Errorf("could not decompress %s: %w", entry.name, err)
		}

		if err := os.WriteFile(targetPath, decompressed, 0644); err != nil {
			return fmt.Errorf("could not write file %s: %w", targetPath, err)
		}

		currentProgress += int64(entry.dataUlen)
		if reporter != nil {
			reporter.SetCurrent(currentProgress)
		}
	}

	return nil
}

type archiveFormat int

const (
	formatSit5 archiveFormat = iota
	formatClassic
)

type sitEntry struct {
	name         string
	dataFork     []byte
	resourceFork []byte
	fileType     [4]byte
	creator      [4]byte
	isFolder     bool
	dataMethod   uint8
	rsrcMethod   uint8
	dataUlen     uint32
	rsrcUlen     uint32
	finderFlags  uint16
	format       archiveFormat
}

type sitArchive struct {
	entries []sitEntry
}

func parseArchive(data []byte) (*sitArchive, error) {
	if len(data) < 80 {
		return nil, fmt.Errorf("file too small")
	}

	// Check for classic SIT! format
	if string(data[0:4]) == "SIT!" {
		return parseSitClassic(data)
	}

	// Check for SIT5 format
	if string(data[0:7]) == "StuffIt" {
		return parseSit5(data)
	}

	return nil, fmt.Errorf("invalid StuffIt signature")
}

func parseSit5(data []byte) (*sitArchive, error) {
	if len(data) < 114 {
		return nil, fmt.Errorf("file too small for SIT5")
	}

	version := data[82]
	flags := data[83]

	if version != 5 {
		return nil, fmt.Errorf("unsupported SIT5 version: %d", version)
	}

	var firstOffset uint32
	if (flags & 0x10) != 0 {
		firstOffset = binary.BigEndian.Uint32(data[88:92])
	} else {
		firstOffset = binary.BigEndian.Uint32(data[88:92]) ^ 0xA5A5A5A5
	}

	numRootEntries := int(binary.BigEndian.Uint16(data[92:94]))
	numTotalEntries := numRootEntries

	entries := make([]sitEntry, 0)
	dirs := make(map[uint32]string)

	pos := int(firstOffset)
	i := 0

	for i < numTotalEntries && pos+48 < len(data) {
		entryStart := uint32(pos)

		// Check ID
		id := binary.BigEndian.Uint32(data[pos : pos+4])
		if id != 0xA5A5A5A5 {
			return nil, fmt.Errorf("invalid SIT5 entry ID at 0x%X: 0x%08X", pos, id)
		}

		entryVersion := data[pos+4]
		headerSize := int(binary.BigEndian.Uint16(data[pos+6 : pos+8]))
		entryFlags := data[pos+9]

		var dirOff uint32
		if (flags & 0x10) != 0 {
			dirOff = binary.BigEndian.Uint32(data[pos+26 : pos+30])
		} else {
			dirOff = binary.BigEndian.Uint32(data[pos+26:pos+30]) ^ 0xA5A5A5A5
		}

		nameLen := int(binary.BigEndian.Uint16(data[pos+30 : pos+32]))
		dataUlen := binary.BigEndian.Uint32(data[pos+34 : pos+38])
		dataClen := binary.BigEndian.Uint32(data[pos+38 : pos+42])

		isDir := (entryFlags & 0x40) != 0

		var dataMethod uint8
		var dirFiles uint16
		if isDir {
			dirFiles = binary.BigEndian.Uint16(data[pos+46 : pos+48])
		} else {
			dataMethod = data[pos+46]
		}

		// Read name
		nameStart := pos + 48
		if nameStart+nameLen > len(data) {
			break
		}
		namePart := string(data[nameStart : nameStart+nameLen])

		// Skip end-of-folder markers
		if isDir && nameLen == 0 {
			nextOff := binary.BigEndian.Uint32(data[pos+22 : pos+26])
			if nextOff != 0 {
				pos = int(nextOff)
			} else {
				break
			}
			continue
		}

		parentPath := dirs[dirOff]
		var name string
		if parentPath == "" {
			name = namePart
		} else {
			name = parentPath + "/" + namePart
		}

		if isDir {
			dirs[entryStart] = name
		}

		// Calculate position after header
		headerEnd := pos + headerSize

		// Skip comment if present
		curPos := nameStart + nameLen
		if curPos+2 <= headerEnd {
			commentSize := int(binary.BigEndian.Uint16(data[curPos : curPos+2]))
			curPos += 4 // comment size + reserved
			if commentSize > 0 {
				curPos += commentSize
			}
		}

		// Read metadata block
		if curPos+14 > len(data) {
			break
		}
		something := binary.BigEndian.Uint16(data[curPos : curPos+2])
		curPos += 4 // something + reserved

		var fileType, creator [4]byte
		copy(fileType[:], data[curPos:curPos+4])
		curPos += 4
		copy(creator[:], data[curPos:curPos+4])
		curPos += 4

		finderFlags := binary.BigEndian.Uint16(data[curPos : curPos+2])
		curPos += 2

		// Skip padding
		if entryVersion == 1 {
			curPos += 22
		} else {
			curPos += 18
		}

		// Resource fork info
		var rsrcUlen, rsrcClen uint32
		var rsrcMethod uint8
		hasRsrc := !isDir && (something&0x01) != 0
		if hasRsrc {
			if curPos+12 > len(data) {
				break
			}
			rsrcUlen = binary.BigEndian.Uint32(data[curPos : curPos+4])
			rsrcClen = binary.BigEndian.Uint32(data[curPos+4 : curPos+8])
			curPos += 10 // rsrc_ulen + rsrc_clen + rsrc_crc
			curPos += 2  // reserved
			rsrcMethod = data[curPos]
			curPos += 2 // method + pass_len
		}

		if isDir {
			entries = append(entries, sitEntry{
				name:        name,
				isFolder:    true,
				fileType:    fileType,
				creator:     creator,
				finderFlags: finderFlags,
				format:      formatSit5,
			})
			numTotalEntries += int(dirFiles)
			if dataUlen != 0 && dataUlen != 0xFFFFFFFF {
				pos = int(dataUlen)
			} else {
				pos += headerSize
			}
		} else {
			dataStart := curPos

			var rsrcData []byte
			if hasRsrc && rsrcClen > 0 {
				if dataStart+int(rsrcClen) > len(data) {
					break
				}
				rsrcData = data[dataStart : dataStart+int(rsrcClen)]
			}

			dataForkStart := dataStart + int(rsrcClen)
			var dataData []byte
			if dataClen > 0 {
				if dataForkStart+int(dataClen) > len(data) {
					break
				}
				dataData = data[dataForkStart : dataForkStart+int(dataClen)]
			}

			entries = append(entries, sitEntry{
				name:         name,
				dataFork:     dataData,
				resourceFork: rsrcData,
				fileType:     fileType,
				creator:      creator,
				isFolder:     false,
				dataMethod:   dataMethod,
				rsrcMethod:   rsrcMethod,
				dataUlen:     dataUlen,
				rsrcUlen:     rsrcUlen,
				finderFlags:  finderFlags,
				format:       formatSit5,
			})

			pos = dataForkStart + int(dataClen)
		}
		i++
	}

	return &sitArchive{entries: entries}, nil
}

func parseSitClassic(data []byte) (*sitArchive, error) {
	const sitEntrySize = 112

	if len(data) < 22 {
		return nil, fmt.Errorf("file too small for classic SIT")
	}

	totalSize := binary.BigEndian.Uint32(data[6:10])
	pos := 22

	entries := make([]sitEntry, 0)
	var currPath []string

	for pos+sitEntrySize <= int(totalSize) && pos+sitEntrySize <= len(data) {
		header := data[pos : pos+sitEntrySize]

		// Verify header CRC
		storedCRC := binary.BigEndian.Uint16(header[110:112])
		computedCRC := crc16(header[:110])
		if storedCRC != computedCRC {
			return nil, fmt.Errorf("header CRC mismatch at 0x%X", pos)
		}

		rsrcMethod := header[0]
		dataMethod := header[1]

		rsrcFolder := rsrcMethod & ^uint8(0x90)
		dataFolder := dataMethod & ^uint8(0x90)

		// Start of folder
		if rsrcFolder == 0x20 || dataFolder == 0x20 {
			nameLen := int(header[2])
			if nameLen > 31 {
				nameLen = 31
			}
			name := string(header[3 : 3+nameLen])
			finderFlags := binary.BigEndian.Uint16(header[74:76])

			var fullPath string
			if len(currPath) == 0 {
				fullPath = name
			} else {
				fullPath = filepath.Join(currPath...) + "/" + name
			}

			entries = append(entries, sitEntry{
				name:        fullPath,
				isFolder:    true,
				finderFlags: finderFlags,
				format:      formatClassic,
			})

			currPath = append(currPath, name)
			pos += sitEntrySize
			continue
		}

		// End of folder
		if rsrcFolder == 0x21 || dataFolder == 0x21 {
			if len(currPath) > 0 {
				currPath = currPath[:len(currPath)-1]
			}
			pos += sitEntrySize
			continue
		}

		// Regular file entry
		nameLen := min(int(header[2]), 31)
		name := string(header[3 : 3+nameLen])

		var fileType, creator [4]byte
		copy(fileType[:], header[66:70])
		copy(creator[:], header[70:74])

		finderFlags := binary.BigEndian.Uint16(header[74:76])
		rsrcUlen := binary.BigEndian.Uint32(header[84:88])
		dataUlen := binary.BigEndian.Uint32(header[88:92])
		rsrcClen := binary.BigEndian.Uint32(header[92:96])
		dataClen := binary.BigEndian.Uint32(header[96:100])

		var fullPath string
		if len(currPath) == 0 {
			fullPath = name
		} else {
			fullPath = filepath.Join(currPath...) + "/" + name
		}

		dataStart := pos + sitEntrySize

		var rsrcData []byte
		if rsrcClen > 0 {
			if dataStart+int(rsrcClen) > len(data) {
				break
			}
			rsrcData = data[dataStart : dataStart+int(rsrcClen)]
		}

		dataForkStart := dataStart + int(rsrcClen)
		var dataData []byte
		if dataClen > 0 {
			if dataForkStart+int(dataClen) > len(data) {
				break
			}
			dataData = data[dataForkStart : dataForkStart+int(dataClen)]
		}

		entries = append(entries, sitEntry{
			name:         fullPath,
			dataFork:     dataData,
			resourceFork: rsrcData,
			fileType:     fileType,
			creator:      creator,
			isFolder:     false,
			dataMethod:   dataMethod & 0x0F,
			rsrcMethod:   rsrcMethod & 0x0F,
			dataUlen:     dataUlen,
			rsrcUlen:     rsrcUlen,
			finderFlags:  finderFlags,
			format:       formatClassic,
		})

		pos = dataForkStart + int(dataClen)
	}

	return &sitArchive{entries: entries}, nil
}

// IBM CRC16 (polynomial 0xA001, reflected)
func crc16(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b)
		for range 8 {
			if (crc & 0x0001) != 0 {
				crc = (crc >> 1) ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}

func decompress(data []byte, method uint8, uncompLen int, format archiveFormat) ([]byte, error) {
	switch method {
	case 0:
		// Store (no compression)
		return data, nil
	case 1:
		// RLE (Run-Length Encoding)
		return decompressMethod1(data, uncompLen)
	case 2:
		// LZC (14-bit LZW, like Unix compress)
		return decompressMethod2(data, uncompLen)
	case 3:
		// Classic Huffman
		return decompressMethod3(data, uncompLen)
	case 13:
		// LZ77 + Huffman
		return decompressMethod13(data, uncompLen)
	case 14:
		// Deflate
		return decompressMethod14(data, uncompLen)
	case 15:
		// Arsenic (BWT + MTF + RLE + Arithmetic)
		return decompressMethod15(data, uncompLen)
	default:
		return nil, fmt.Errorf("unsupported compression method: %d", method)
	}
}
