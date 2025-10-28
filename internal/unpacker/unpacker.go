package unpacker

import (
	"io"
	"path/filepath"
	"strings"
)

type Extension int

const (
	ExtensionUnknown Extension = iota
	ExtensionTar
	ExtensionGunzip
	ExtensionBzip2
	ExtensionXZ
)

type Extractor interface {
	Extract(io.Reader)
	ExtractFile(string, io.Reader)
}

func Unpack(input, output string) error {

	return nil
}

func getAllExtensions(filename string) []Extension {
	var result []Extension

	for {
		fileType, ext := getFileType(filename)
		if ext == "" {
			break
		}

		result = append([]Extension{fileType}, result...)
		filename = strings.TrimSuffix(filename, ext)
	}

	return result
}

func getFileType(filename string) (Extension, string) {
	extension := filepath.Ext(filename)
	if len(extension) > 1 {
		return toExtension(extension[1:]), extension
	}

	return ExtensionUnknown, extension
}

func toExtension(extension string) Extension {
	switch extension {
	case "tar":
		return ExtensionTar
	case "gzip":
	case "gz":
		return ExtensionGunzip
	case "bz2":
		return ExtensionBzip2
	case "xz":
		return ExtensionXZ
	default:
		return ExtensionUnknown
	}

	return ExtensionUnknown
}
